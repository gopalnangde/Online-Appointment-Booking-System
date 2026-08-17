<template>
  <div class="split-auth-container">
    <div class="auth-overlay"></div>

    <div class="container split-auth-inner">
      <!-- Left Side: Informative & Visual Copy -->
      <div class="auth-left-content">
        <div class="auth-brand-badge">
          <i class="pi pi-shield brand-icon"></i>
          <span>Account Recovery</span>
        </div>

        <h1 class="auth-hero-title">
          Reset Your <span class="highlight">Password</span>
        </h1>

        <p class="auth-hero-desc">
          Don't worry! Enter your registered Gmail address to receive a secure 6-digit verification OTP code.
        </p>

        <div class="feature-bullets">
          <div class="bullet-item">
            <i class="pi pi-check-circle bullet-icon"></i>
            <span>Instant OTP sent via Gmail SMTP</span>
          </div>
          <div class="bullet-item">
            <i class="pi pi-check-circle bullet-icon"></i>
            <span>10-minute secure token window</span>
          </div>
          <div class="bullet-item">
            <i class="pi pi-check-circle bullet-icon"></i>
            <span>End-to-end encrypted reset process</span>
          </div>
        </div>
      </div>

      <!-- Right Side: Glassmorphic Password Reset Card -->
      <div class="auth-right-content">
        <div class="glass-card">
          <!-- Step 1: Request OTP -->
          <div v-if="step === 1">
            <div class="glass-logo">
              <i class="pi pi-key logo-icon"></i>
              <span class="logo-text">Forgot Password</span>
            </div>
            <p class="step-subtext">Enter your email to receive a 6-digit OTP code</p>

            <PMessage v-if="error" severity="error" :closable="false" style="margin-bottom: 18px;">
              {{ error }}
            </PMessage>

            <form class="auth-form" @submit.prevent="handleSendOTP">
              <div class="form-group">
                <label class="glass-label">Registered Gmail Address</label>
                <div class="input-wrapper">
                  <i class="pi pi-envelope input-icon"></i>
                  <PInputText
                    v-model="email"
                    type="email"
                    placeholder="yourname@gmail.com"
                    class="glass-input"
                    required
                  />
                </div>
              </div>

              <PButton
                type="submit"
                label="Send OTP Code"
                icon="pi pi-send"
                :loading="loading"
                class="glass-submit-btn"
              />
            </form>

            <div class="auth-footer">
              Remember your password?
              <router-link to="/login" class="auth-link">Back to Login</router-link>
            </div>
          </div>

          <!-- Step 2: Verify OTP & Enter New Password -->
          <div v-else-if="step === 2">
            <div class="glass-logo">
              <i class="pi pi-lock logo-icon"></i>
              <span class="logo-text">Verify & Reset</span>
            </div>

            <div class="email-badge">
              <span>{{ email }}</span>
              <button class="change-email-btn" @click="step = 1; error = '';">Change</button>
            </div>

            <PMessage v-if="error" severity="error" :closable="false" style="margin-bottom: 18px;">
              {{ error }}
            </PMessage>
            <PMessage v-if="success" severity="success" :closable="false" style="margin-bottom: 18px;">
              {{ success }}
            </PMessage>

            <form class="auth-form" @submit.prevent="handleResetPassword">
              <div class="form-group">
                <label class="glass-label">Enter 6-Digit OTP Code</label>
                <div class="input-wrapper">
                  <i class="pi pi-hashtag input-icon"></i>
                  <PInputText
                    v-model="otp"
                    type="text"
                    maxlength="6"
                    placeholder="123456"
                    class="glass-input otp-input"
                    required
                  />
                </div>
              </div>

              <div class="form-group">
                <label class="glass-label">New Password (min 8 characters)</label>
                <div class="input-wrapper">
                  <i class="pi pi-lock input-icon"></i>
                  <PInputText
                    v-model="newPassword"
                    type="password"
                    placeholder="New password"
                    class="glass-input"
                    required
                  />
                </div>
              </div>

              <div class="form-group">
                <label class="glass-label">Confirm New Password</label>
                <div class="input-wrapper">
                  <i class="pi pi-check-square input-icon"></i>
                  <PInputText
                    v-model="confirmPassword"
                    type="password"
                    placeholder="Confirm password"
                    class="glass-input"
                    required
                  />
                </div>
              </div>

              <PButton
                type="submit"
                label="Reset Password"
                icon="pi pi-check-circle"
                :loading="loading"
                class="glass-submit-btn"
              />
            </form>

            <div class="timer-section">
              <button
                type="button"
                class="resend-btn"
                :disabled="resendCountdown > 0 || loading"
                @click="handleResendOTP"
              >
                <i class="pi pi-refresh"></i>
                <span v-if="resendCountdown > 0">Resend OTP in {{ resendCountdown }}s</span>
                <span v-else>Resend OTP Code</span>
              </button>
            </div>
          </div>

          <!-- Step 3: Success Screen -->
          <div v-else-if="step === 3" class="success-screen">
            <div class="success-icon-box">
              <i class="pi pi-check-circle success-icon"></i>
            </div>

            <h3 class="success-title">Password Reset Complete!</h3>
            <p class="success-desc">Your password has been updated successfully. You can now login with your new credentials.</p>

            <router-link to="/login">
              <PButton label="Proceed to Sign In" icon="pi pi-sign-in" class="glass-submit-btn" />
            </router-link>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { forgotPassword, resetPassword } from '../services/api.js'

export default {
  name: 'ForgotPasswordPage',
  data() {
    return {
      step: 1, // 1: email, 2: otp + password, 3: success
      email: '',
      otp: '',
      newPassword: '',
      confirmPassword: '',
      loading: false,
      error: '',
      success: '',
      resendCountdown: 0,
      timer: null,
    }
  },
  beforeUnmount() {
    if (this.timer) clearInterval(this.timer)
  },
  methods: {
    startCountdown() {
      this.resendCountdown = 60
      if (this.timer) clearInterval(this.timer)
      this.timer = setInterval(() => {
        if (this.resendCountdown > 0) {
          this.resendCountdown--
        } else {
          clearInterval(this.timer)
        }
      }, 1000)
    },
    async handleSendOTP() {
      this.error = ''
      this.loading = true

      try {
        const { data } = await forgotPassword({ email: this.email })
        if (data.success) {
          this.step = 2
          this.success = data.message || 'OTP code sent to your email address.'
          this.startCountdown()
        } else {
          this.error = data.message || 'Failed to send OTP. Check your email address.'
        }
      } catch (err) {
        this.error = 'Unable to connect to backend server.'
      } finally {
        this.loading = false
      }
    },
    async handleResendOTP() {
      if (this.resendCountdown > 0) return
      this.error = ''
      this.success = ''
      this.loading = true

      try {
        const { data } = await forgotPassword({ email: this.email })
        if (data.success) {
          this.success = 'A new OTP code has been sent to your email.'
          this.startCountdown()
        } else {
          this.error = data.message
        }
      } catch (err) {
        this.error = 'Failed to resend OTP code.'
      } finally {
        this.loading = false
      }
    },
    async handleResetPassword() {
      this.error = ''
      this.success = ''

      if (this.otp.length !== 6) {
        this.error = 'Please enter a valid 6-digit OTP code.'
        return
      }

      if (this.newPassword.length < 8) {
        this.error = 'New password must be at least 8 characters long.'
        return
      }

      if (this.newPassword !== this.confirmPassword) {
        this.error = 'Passwords do not match.'
        return
      }

      this.loading = true

      try {
        const { data } = await resetPassword({
          email: this.email,
          otp: this.otp,
          new_password: this.newPassword,
        })

        if (data.success) {
          this.step = 3
        } else {
          this.error = data.message || 'Failed to reset password. Please check your OTP.'
        }
      } catch (err) {
        this.error = 'Unable to connect to server.'
      } finally {
        this.loading = false
      }
    },
  },
}
</script>

<style scoped>
.split-auth-container {
  min-height: calc(100vh - 90px);
  display: flex;
  align-items: center;
  position: relative;
  background: linear-gradient(135deg, rgba(2, 44, 115, 0.92) 0%, rgba(0, 82, 204, 0.88) 50%, rgba(0, 102, 255, 0.88) 100%),
              url('/auth_bg.png') center/cover no-repeat;
  padding: 60px 0;
  overflow: hidden;
}

.split-auth-inner {
  display: grid;
  grid-template-columns: 1.1fr 0.9fr;
  gap: 48px;
  align-items: center;
  position: relative;
  z-index: 10;
}

@media (max-width: 960px) {
  .split-auth-inner {
    grid-template-columns: 1fr;
  }
  .auth-left-content {
    text-align: center;
  }
  .bullet-item {
    justify-content: center;
  }
}

.auth-left-content {
  color: #FFFFFF;
}

.auth-brand-badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  background: rgba(255, 255, 255, 0.15);
  backdrop-filter: blur(8px);
  padding: 6px 16px;
  border-radius: var(--radius-full, 9999px);
  font-size: 0.85rem;
  font-weight: 700;
  margin-bottom: 24px;
}

.brand-icon {
  color: #60A5FA;
  font-size: 1.1rem;
}

.auth-hero-title {
  font-size: 3rem;
  font-weight: 800;
  line-height: 1.15;
  margin-bottom: 16px;
  letter-spacing: -0.02em;
}

.auth-hero-title .highlight {
  color: #60A5FA;
}

.auth-hero-desc {
  font-size: 1.1rem;
  opacity: 0.9;
  line-height: 1.6;
  margin-bottom: 32px;
  max-width: 520px;
}

.feature-bullets {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.bullet-item {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 1rem;
  font-weight: 600;
  color: rgba(255, 255, 255, 0.92);
}

.bullet-icon {
  color: #60A5FA;
  font-size: 1.25rem;
}

.auth-right-content {
  display: flex;
  justify-content: center;
}

.glass-card {
  width: 100%;
  max-width: 440px;
  background: rgba(255, 255, 255, 0.14);
  backdrop-filter: blur(24px);
  -webkit-backdrop-filter: blur(24px);
  border: 1px solid rgba(255, 255, 255, 0.28);
  border-radius: 24px;
  padding: 40px 36px;
  box-shadow: 0 30px 60px rgba(0, 0, 0, 0.3);
  color: #FFFFFF;
}

.glass-logo {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  font-size: 1.4rem;
  font-weight: 800;
  color: #FFFFFF;
  margin-bottom: 8px;
}

.logo-icon {
  font-size: 1.6rem;
  color: #60A5FA;
}

.step-subtext {
  text-align: center;
  font-size: 0.88rem;
  color: rgba(255, 255, 255, 0.82);
  margin-bottom: 24px;
}

.email-badge {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: rgba(0, 0, 0, 0.25);
  border: 1px solid rgba(255, 255, 255, 0.2);
  padding: 8px 14px;
  border-radius: 10px;
  font-size: 0.88rem;
  margin-bottom: 20px;
}

.change-email-btn {
  background: transparent;
  border: none;
  color: #60A5FA;
  font-weight: 700;
  cursor: pointer;
  font-size: 0.8rem;
}

.change-email-btn:hover {
  text-decoration: underline;
}

.auth-form {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.glass-label {
  font-size: 0.85rem;
  font-weight: 600;
  color: rgba(255, 255, 255, 0.9);
}

.input-wrapper {
  position: relative;
  display: flex;
  align-items: center;
}

.input-icon {
  position: absolute;
  left: 16px;
  color: #64748B;
  font-size: 1rem;
  z-index: 2;
}

.glass-input {
  width: 100%;
  padding-left: 44px !important;
  border-radius: 12px !important;
  background: #FFFFFF !important;
  border: 1px solid rgba(255, 255, 255, 0.4) !important;
  color: #0F172A !important;
  font-size: 0.92rem !important;
  height: 46px;
}

.otp-input {
  letter-spacing: 4px;
  font-size: 1.1rem !important;
  font-weight: 700;
}

.glass-submit-btn {
  width: 100%;
  height: 48px;
  background: #062863 !important;
  border-color: #062863 !important;
  color: #FFFFFF !important;
  font-weight: 700 !important;
  font-size: 0.95rem !important;
  border-radius: 12px !important;
  margin-top: 8px;
  transition: all 0.2s ease !important;
}

.glass-submit-btn:hover {
  background: #041B44 !important;
  border-color: #041B44 !important;
  transform: translateY(-1px);
}

.auth-footer {
  margin-top: 28px;
  text-align: center;
  font-size: 0.88rem;
  color: rgba(255, 255, 255, 0.8);
}

.auth-link {
  color: #FFFFFF;
  font-weight: 700;
  text-decoration: underline;
  margin-left: 4px;
}

.auth-link:hover {
  color: #60A5FA;
}

.timer-section {
  margin-top: 20px;
  text-align: center;
}

.resend-btn {
  background: transparent;
  border: none;
  color: rgba(255, 255, 255, 0.85);
  font-size: 0.85rem;
  font-weight: 600;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.resend-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.resend-btn:not(:disabled):hover {
  color: #60A5FA;
}

.success-screen {
  text-align: center;
  padding: 10px 0;
}

.success-icon-box {
  width: 70px;
  height: 70px;
  border-radius: 50%;
  background: rgba(34, 197, 94, 0.2);
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 20px auto;
}

.success-icon {
  font-size: 2.5rem;
  color: #4ADE80;
}

.success-title {
  font-size: 1.4rem;
  font-weight: 700;
  margin-bottom: 10px;
}

.success-desc {
  font-size: 0.9rem;
  color: rgba(255, 255, 255, 0.85);
  line-height: 1.5;
  margin-bottom: 24px;
}
</style>
