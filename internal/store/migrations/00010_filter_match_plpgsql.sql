-- +goose Up
-- sp_filter_match was a LANGUAGE sql function: one statement whose CASE holds
-- an EXISTS sub-select per filter kind. Postgres starts the executor of that
-- statement on every call and initializes every sub-select, used or not, which
-- costs 150 to 250 microseconds per row. A Mailpit style search or list scans
-- every message of the project, so 100k messages took 12 to 25 seconds.
--
-- The same semantics in plpgsql: one IF branch per kind, each its own cached
-- expression, so only the branch of the term runs and the plain column
-- comparisons take the simple expression fast path. Behaviour is unchanged: a
-- term fails unless its match equals (NOT negate), and an unknown kind
-- yields NULL, so it fails whatever the negation (fail closed).

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION sp_filter_match(
    p_id bigint, p_from text, p_subject text, p_message_id text, p_text text,
    p_read_at timestamptz, p_received_at timestamptz, p_size bigint, p_headers jsonb,
    kinds text[], vals text[], negs boolean[])
RETURNS boolean
LANGUAGE plpgsql STABLE
AS $$
DECLARE
    i   integer;
    k   text;
    v   text;
    hit boolean;
BEGIN
    FOR i IN 1 .. COALESCE(cardinality(kinds), 0) LOOP
        k := kinds[i];
        v := vals[i];
        hit := NULL;
        IF k = 'from' THEN
            hit := p_from ILIKE v;
        ELSIF k = 'subject' THEN
            hit := p_subject ILIKE v;
        ELSIF k = 'message-id' THEN
            hit := p_message_id ILIKE v;
        ELSIF k = 'is-read' THEN
            hit := p_read_at IS NOT NULL;
        ELSIF k = 'after' THEN
            hit := p_received_at >= v::timestamptz;
        ELSIF k = 'before' THEN
            hit := p_received_at <= v::timestamptz;
        ELSIF k = 'larger' THEN
            hit := p_size > v::bigint;
        ELSIF k = 'smaller' THEN
            hit := p_size < v::bigint;
        ELSIF k = 'to' THEN
            hit := EXISTS (SELECT 1 FROM message_recipients r
                WHERE r.message_id = p_id AND r.kind = 'to' AND r.address ILIKE v);
        ELSIF k = 'cc' THEN
            hit := EXISTS (SELECT 1 FROM message_recipients r
                WHERE r.message_id = p_id AND r.kind = 'cc' AND r.address ILIKE v);
        ELSIF k = 'bcc' THEN
            hit := EXISTS (SELECT 1 FROM message_recipients r
                WHERE r.message_id = p_id AND r.address ILIKE v
                  AND (r.kind = 'bcc' OR (r.kind = 'envelope' AND NOT EXISTS (
                        SELECT 1 FROM message_recipients o
                        WHERE o.message_id = p_id AND o.kind IN ('to', 'cc')
                          AND lower(o.address) = lower(r.address)))));
        ELSIF k = 'reply-to' THEN
            hit := EXISTS (
                SELECT 1 FROM jsonb_array_elements_text(
                    CASE WHEN jsonb_typeof(p_headers -> 'Reply-To') = 'array'
                         THEN p_headers -> 'Reply-To' ELSE '[]'::jsonb END) h(x)
                WHERE h.x ILIKE v);
        ELSIF k = 'addressed' THEN
            hit := p_from ILIKE v;
            IF hit IS NOT TRUE THEN
                hit := EXISTS (SELECT 1 FROM message_recipients r
                    WHERE r.message_id = p_id AND r.kind <> 'envelope' AND r.address ILIKE v);
            END IF;
            IF hit IS NOT TRUE THEN
                hit := EXISTS (
                    SELECT 1 FROM jsonb_array_elements_text(
                        CASE WHEN jsonb_typeof(p_headers -> 'Reply-To') = 'array'
                             THEN p_headers -> 'Reply-To' ELSE '[]'::jsonb END) h(x)
                    WHERE h.x ILIKE v);
            END IF;
        ELSIF k = 'tag' THEN
            hit := EXISTS (SELECT 1 FROM message_tags mt JOIN tags g ON g.id = mt.tag_id
                WHERE mt.message_id = p_id AND lower(g.name) = lower(v));
        ELSIF k = 'is-tagged' THEN
            hit := EXISTS (SELECT 1 FROM message_tags mt WHERE mt.message_id = p_id);
        ELSIF k = 'has-attachment' THEN
            hit := EXISTS (SELECT 1 FROM attachments a WHERE a.message_id = p_id AND NOT a.inline);
        ELSIF k = 'has-inline' THEN
            hit := EXISTS (SELECT 1 FROM attachments a WHERE a.message_id = p_id AND a.inline);
        ELSIF k = 'text' THEN
            hit := p_subject ILIKE v OR p_text ILIKE v OR p_from ILIKE v;
            IF hit IS NOT TRUE THEN
                hit := EXISTS (SELECT 1 FROM message_recipients r
                    WHERE r.message_id = p_id AND r.address ILIKE v);
            END IF;
        END IF;
        IF hit IS DISTINCT FROM (NOT negs[i]) THEN
            RETURN false;
        END IF;
    END LOOP;
    RETURN true;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- Back to the single statement SQL function of migration 00005.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION sp_filter_match(
    p_id bigint, p_from text, p_subject text, p_message_id text, p_text text,
    p_read_at timestamptz, p_received_at timestamptz, p_size bigint, p_headers jsonb,
    kinds text[], vals text[], negs boolean[])
RETURNS boolean
LANGUAGE sql STABLE
AS $$
    SELECT cardinality(kinds) = 0 OR NOT EXISTS (
        SELECT 1
        FROM unnest(kinds, vals, negs) AS t(kind, val, neg)
        WHERE (CASE t.kind
            WHEN 'from' THEN p_from ILIKE t.val
            WHEN 'to' THEN EXISTS (SELECT 1 FROM message_recipients r
                WHERE r.message_id = p_id AND r.kind = 'to' AND r.address ILIKE t.val)
            WHEN 'cc' THEN EXISTS (SELECT 1 FROM message_recipients r
                WHERE r.message_id = p_id AND r.kind = 'cc' AND r.address ILIKE t.val)
            WHEN 'bcc' THEN EXISTS (SELECT 1 FROM message_recipients r
                WHERE r.message_id = p_id AND r.address ILIKE t.val
                  AND (r.kind = 'bcc' OR (r.kind = 'envelope' AND NOT EXISTS (
                        SELECT 1 FROM message_recipients o
                        WHERE o.message_id = p_id AND o.kind IN ('to', 'cc')
                          AND lower(o.address) = lower(r.address)))))
            WHEN 'reply-to' THEN EXISTS (
                SELECT 1 FROM jsonb_array_elements_text(
                    CASE WHEN jsonb_typeof(p_headers -> 'Reply-To') = 'array'
                         THEN p_headers -> 'Reply-To' ELSE '[]'::jsonb END) h(v)
                WHERE h.v ILIKE t.val)
            WHEN 'addressed' THEN p_from ILIKE t.val
                OR EXISTS (SELECT 1 FROM message_recipients r
                           WHERE r.message_id = p_id AND r.kind <> 'envelope' AND r.address ILIKE t.val)
                OR EXISTS (
                    SELECT 1 FROM jsonb_array_elements_text(
                        CASE WHEN jsonb_typeof(p_headers -> 'Reply-To') = 'array'
                             THEN p_headers -> 'Reply-To' ELSE '[]'::jsonb END) h(v)
                    WHERE h.v ILIKE t.val)
            WHEN 'subject' THEN p_subject ILIKE t.val
            WHEN 'message-id' THEN p_message_id ILIKE t.val
            WHEN 'tag' THEN EXISTS (SELECT 1 FROM message_tags mt JOIN tags g ON g.id = mt.tag_id
                WHERE mt.message_id = p_id AND lower(g.name) = lower(t.val))
            WHEN 'is-read' THEN p_read_at IS NOT NULL
            WHEN 'is-tagged' THEN EXISTS (SELECT 1 FROM message_tags mt WHERE mt.message_id = p_id)
            WHEN 'has-attachment' THEN EXISTS (SELECT 1 FROM attachments a
                WHERE a.message_id = p_id AND NOT a.inline)
            WHEN 'has-inline' THEN EXISTS (SELECT 1 FROM attachments a
                WHERE a.message_id = p_id AND a.inline)
            WHEN 'after' THEN p_received_at >= t.val::timestamptz
            WHEN 'before' THEN p_received_at <= t.val::timestamptz
            WHEN 'larger' THEN p_size > t.val::bigint
            WHEN 'smaller' THEN p_size < t.val::bigint
            WHEN 'text' THEN p_subject ILIKE t.val
                OR p_text ILIKE t.val
                OR p_from ILIKE t.val
                OR EXISTS (SELECT 1 FROM message_recipients r
                           WHERE r.message_id = p_id AND r.address ILIKE t.val)
            ELSE NULL
        END) IS DISTINCT FROM (NOT t.neg)
    )
$$;
-- +goose StatementEnd
