export type NotificationAuthMode =
  | "oauth"
  | "webhook"
  | "basic"
  | "bearer"
  | "bot_token";

export type NotificationAppDescriptor = {
  app: string;
  displayName: string;
  deliveryType: string;
  preferredAuthMode: NotificationAuthMode;
  supportsOAuth: boolean;
  fields: string[];
  notes?: string;
};

export type NotificationDestination = {
  id: number;
  app: string;
  name: string;
  enabled: boolean;
  authMode: NotificationAuthMode;
  webhookUrl?: string;
  authUsername?: string;
  hasAuthToken: boolean;
  oauthClientId?: string;
  oauthAuthUrl?: string;
  oauthTokenURL?: string;
  oauthScopes?: string[];
  hasOAuthClientSecret: boolean;
  hasOAuthAccessToken: boolean;
  hasOAuthRefreshToken: boolean;
  oauthExpiresAt?: string;
  config?: Record<string, any>;
  createdAt: string;
  updatedAt: string;
};

export type CreateNotificationDestinationRequest = {
  app: string;
  name: string;
  enabled?: boolean;
  authMode?: NotificationAuthMode;
  webhookUrl?: string;
  authUsername?: string;
  authToken?: string;
  oauthClientId?: string;
  oauthClientSecret?: string;
  oauthAuthUrl?: string;
  oauthTokenUrl?: string;
  oauthScopes?: string[];
  config?: Record<string, any>;
};

export type NotificationOAuthConnectResponse = {
  authorizeUrl: string;
  state: string;
};
