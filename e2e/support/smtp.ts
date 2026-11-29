import nodemailer from 'nodemailer';
import { env } from './env';

export interface Mail {
  username: string;
  secret: string;
  subject: string;
  text?: string;
  html?: string;
  from?: string;
  to?: string;
}

/**
 * Sends one message through the real SMTP port with project credentials and
 * resolves once the server accepted it (the DATA reply comes after the
 * message is stored, so the message exists when this returns).
 */
export async function sendMail(mail: Mail): Promise<void> {
  const transport = nodemailer.createTransport({
    host: env.smtpHost,
    port: env.smtpPort,
    secure: false,
    ignoreTLS: true,
    auth: { user: mail.username, pass: mail.secret }
  });
  try {
    await transport.sendMail({
      from: mail.from ?? 'App <app@example.test>',
      to: mail.to ?? 'dev@example.test',
      subject: mail.subject,
      text: mail.text,
      html: mail.html
    });
  } finally {
    transport.close();
  }
}
