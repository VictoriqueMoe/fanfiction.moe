export type TwoFactorStatusResponse = {
    enabled: boolean;
};

export type TwoFactorEnrolmentRequest = {
    current_password: string;
};

export type TwoFactorEnrolmentResponse = {
    secret: string;
    otpauth_uri: string;
};

export type TwoFactorCodeRequest = {
    code: string;
};

export type TwoFactorVerifyRequest = {
    code: string;
    trust_device: boolean;
};

export type TwoFactorRecoveryCodesResponse = {
    recovery_codes: string[];
};

export type TwoFactorChallengeResponse = {
    two_factor_required: true;
};
