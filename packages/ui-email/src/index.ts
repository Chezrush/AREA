/**
 * The email library: the blocks every email is built from, the 35 emails and their rendering.
 */
import accountDeleted from './emails/account-deleted.tsx';
import accountDisabled from './emails/account-disabled.tsx';
import accountReactivated from './emails/account-reactivated.tsx';
import automationPaused from './emails/automation-paused.tsx';
import backofficeApproval from './emails/backoffice-approval.tsx';
import backofficeInvitation from './emails/backoffice-invitation.tsx';
import betaInvitation from './emails/beta-invitation.tsx';
import betaVersion from './emails/beta-version.tsx';
import deletionScheduled from './emails/deletion-scheduled.tsx';
import emailChangeConfirm from './emails/email-change-confirm.tsx';
import emailChangeWarning from './emails/email-change-warning.tsx';
import exportReady from './emails/export-ready.tsx';
import identityLinked from './emails/identity-linked.tsx';
import incidentResolved from './emails/incident-resolved.tsx';
import invitationAccepted from './emails/invitation-accepted.tsx';
import loginCode from './emails/login-code.tsx';
import maintenance from './emails/maintenance.tsx';
import newSignIn from './emails/new-sign-in.tsx';
import ownershipOffer from './emails/ownership-offer.tsx';
import passwordChanged from './emails/password-changed.tsx';
import passwordReset from './emails/password-reset.tsx';
import removedFromTeam from './emails/removed-from-team.tsx';
import reviewRequest from './emails/review-request.tsx';
import roleChanged from './emails/role-changed.tsx';
import runFailed from './emails/run-failed.tsx';
import serviceReconnect from './emails/service-reconnect.tsx';
import signInBlocked from './emails/sign-in-blocked.tsx';
import supportAccessClosed from './emails/support-access-closed.tsx';
import supportAccessOpened from './emails/support-access-opened.tsx';
import teamDeleted from './emails/team-deleted.tsx';
import teamInvitation from './emails/team-invitation.tsx';
import twoStepDisabled from './emails/two-step-disabled.tsx';
import twoStepEnabled from './emails/two-step-enabled.tsx';
import weeklySummary from './emails/weekly-summary.tsx';
import welcome from './emails/welcome.tsx';

export {
  Block,
  type ButtonVariant,
  MailButton,
  MailCode,
  MailDataBox,
  MailFallbackLink,
  MailList,
  MailNote,
  MailQuote,
  MailStats,
  MailText,
  MailTitle,
} from './components/blocks.tsx';
export { MailDrop } from './components/Drop.tsx';
export { Icon } from './components/Icon.tsx';
export type { IconName } from './components/icons.ts';
export { MailLogo } from './components/Logo.tsx';
export { type FooterSpec, MailLayout, type MailLayoutProps } from './components/MailLayout.tsx';
export { MailWord } from './components/MailWord.tsx';
export type { Tone } from './drawings.ts';
export type { AccountDeletedProps } from './emails/account-deleted.tsx';
export type { AccountDisabledProps } from './emails/account-disabled.tsx';
export type { AccountReactivatedProps } from './emails/account-reactivated.tsx';
export type { AutomationPausedProps } from './emails/automation-paused.tsx';
export type { BackofficeApprovalProps } from './emails/backoffice-approval.tsx';
export type { BackofficeInvitationProps } from './emails/backoffice-invitation.tsx';
export type { BetaInvitationProps } from './emails/beta-invitation.tsx';
export type { BetaVersionProps } from './emails/beta-version.tsx';
export type { DeletionScheduledProps } from './emails/deletion-scheduled.tsx';
export type { EmailChangeConfirmProps } from './emails/email-change-confirm.tsx';
export type { EmailChangeWarningProps } from './emails/email-change-warning.tsx';
export type { ExportReadyProps } from './emails/export-ready.tsx';
export type { IdentityLinkedProps } from './emails/identity-linked.tsx';
export type { IncidentResolvedProps } from './emails/incident-resolved.tsx';
export type { InvitationAcceptedProps } from './emails/invitation-accepted.tsx';
export type { LoginCodeProps } from './emails/login-code.tsx';
export type { MaintenanceProps } from './emails/maintenance.tsx';
export type { NewSignInProps } from './emails/new-sign-in.tsx';
export type { OwnershipOfferProps } from './emails/ownership-offer.tsx';
export type { PasswordChangedProps } from './emails/password-changed.tsx';
export type { PasswordResetProps } from './emails/password-reset.tsx';
export type { RemovedFromTeamProps } from './emails/removed-from-team.tsx';
export type { ReviewRequestProps } from './emails/review-request.tsx';
export type { RoleChangedProps } from './emails/role-changed.tsx';
export type { RunFailedProps } from './emails/run-failed.tsx';
export type { ServiceReconnectProps } from './emails/service-reconnect.tsx';
export type { SignInBlockedProps } from './emails/sign-in-blocked.tsx';
export type { SupportAccessClosedProps } from './emails/support-access-closed.tsx';
export type { SupportAccessOpenedProps } from './emails/support-access-opened.tsx';
export type { TeamDeletedProps } from './emails/team-deleted.tsx';
export type { TeamInvitationProps } from './emails/team-invitation.tsx';
export type { TwoStepDisabledProps } from './emails/two-step-disabled.tsx';
export type { TwoStepEnabledProps } from './emails/two-step-enabled.tsx';
export type { WeeklySummaryProps } from './emails/weekly-summary.tsx';
export type { WelcomeProps } from './emails/welcome.tsx';
export { type Lang, toLang } from './lang.ts';
export {
  type BrandProps,
  defineMail,
  type MailContent,
  type MailTemplate,
  type RenderedMail,
  renderMail,
  type Sender,
  type SessionFacts,
} from './mail.tsx';

export {
  accountDeleted,
  accountDisabled,
  accountReactivated,
  automationPaused,
  backofficeApproval,
  backofficeInvitation,
  betaInvitation,
  betaVersion,
  deletionScheduled,
  emailChangeConfirm,
  emailChangeWarning,
  exportReady,
  identityLinked,
  incidentResolved,
  invitationAccepted,
  loginCode,
  maintenance,
  newSignIn,
  ownershipOffer,
  passwordChanged,
  passwordReset,
  removedFromTeam,
  reviewRequest,
  roleChanged,
  runFailed,
  serviceReconnect,
  signInBlocked,
  supportAccessClosed,
  supportAccessOpened,
  teamDeleted,
  teamInvitation,
  twoStepDisabled,
  twoStepEnabled,
  weeklySummary,
  welcome,
};

/** Every email by its file name, in the order of the design boards. */
export const templates = {
  welcome: welcome,
  'email-change-confirm': emailChangeConfirm,
  'email-change-warning': emailChangeWarning,
  'identity-linked': identityLinked,
  'export-ready': exportReady,
  'account-disabled': accountDisabled,
  'account-reactivated': accountReactivated,
  'deletion-scheduled': deletionScheduled,
  'account-deleted': accountDeleted,
  'login-code': loginCode,
  'password-reset': passwordReset,
  'password-changed': passwordChanged,
  'new-sign-in': newSignIn,
  'sign-in-blocked': signInBlocked,
  'two-step-enabled': twoStepEnabled,
  'two-step-disabled': twoStepDisabled,
  'service-reconnect': serviceReconnect,
  'run-failed': runFailed,
  'automation-paused': automationPaused,
  'review-request': reviewRequest,
  'weekly-summary': weeklySummary,
  'team-invitation': teamInvitation,
  'invitation-accepted': invitationAccepted,
  'role-changed': roleChanged,
  'removed-from-team': removedFromTeam,
  'ownership-offer': ownershipOffer,
  'team-deleted': teamDeleted,
  'support-access-opened': supportAccessOpened,
  'support-access-closed': supportAccessClosed,
  'backoffice-invitation': backofficeInvitation,
  'backoffice-approval': backofficeApproval,
  maintenance: maintenance,
  'incident-resolved': incidentResolved,
  'beta-invitation': betaInvitation,
  'beta-version': betaVersion,
} as const;
