<template>
  <footer class="footer-wrapper">
    <div class="container">
      <div class="footer-card">
        <!-- Top Section: Brand & Links Grid -->
        <div class="footer-top">
          <!-- Left: Brand Info & Social Icons -->
          <div class="brand-column">
            <div class="logo-box">
              <div class="logo-badge">
                <i class="pi pi-calendar-plus logo-icon"></i>
              </div>
              <span class="logo-text">Appointly</span>
            </div>

            <p class="brand-description">
              Appointly empowers clients and service providers to manage bookings seamlessly — making scheduling easier, faster, and reliable.
            </p>

            <div class="social-links">
              <a href="#" class="social-icon" title="Twitter / X" @click.prevent><i class="pi pi-twitter"></i></a>
              <a href="#" class="social-icon" title="Instagram" @click.prevent><i class="pi pi-instagram"></i></a>
              <a href="#" class="social-icon" title="LinkedIn" @click.prevent><i class="pi pi-linkedin"></i></a>
              <a href="#" class="social-icon" title="GitHub" @click.prevent><i class="pi pi-github"></i></a>
            </div>
          </div>

          <!-- Right: 3 Column Links Grid -->
          <div class="links-columns">
            <div class="link-group">
              <h4 class="group-title">Platform</h4>
              <router-link to="/">Home</router-link>
              <router-link to="/providers">Browse Providers</router-link>
              <router-link v-if="!isLoggedIn" to="/register">Sign Up</router-link>
              <router-link v-else to="/appointments">My Appointments</router-link>
              <router-link v-if="isLoggedIn && user?.role === 'ServiceProvider'" to="/provider/dashboard">My Practice</router-link>
            </div>

            <div class="link-group">
              <h4 class="group-title">Services</h4>
              <router-link to="/providers">Healthcare</router-link>
              <router-link to="/providers">Consultation</router-link>
              <router-link to="/providers">Fitness & Wellness</router-link>
              <router-link to="/providers">Professional Services</router-link>
            </div>

            <div class="link-group">
              <h4 class="group-title">Company</h4>
              <router-link to="/profile" v-if="isLoggedIn">My Account</router-link>
              <router-link to="/">About Us</router-link>
              <router-link to="/providers">Contact Us</router-link>
              <router-link to="/providers">Help & Support</router-link>
            </div>
          </div>
        </div>

        <div class="footer-divider"></div>

        <!-- Bottom Section: Copyright & Legal Links -->
        <div class="footer-bottom">
          <p class="copyright">&copy; {{ year }} Appointly. All rights reserved.</p>

          <div class="legal-links">
            <router-link to="/">Privacy Policy</router-link>
            <router-link to="/">Terms of Service</router-link>
            <router-link to="/">Cookie Settings</router-link>
          </div>
        </div>
      </div>
    </div>
  </footer>
</template>

<script>
export default {
  name: 'AppFooter',
  data() {
    return {
      isLoggedIn: false,
      user: null,
    }
  },
  computed: {
    year() {
      return new Date().getFullYear()
    },
  },
  methods: {
    checkAuth() {
      const token = localStorage.getItem('token')
      const userData = localStorage.getItem('user')
      this.isLoggedIn = !!token
      this.user = userData ? JSON.parse(userData) : null
    },
  },
  created() {
    this.checkAuth()
  },
  mounted() {
    window.addEventListener('auth-change', this.checkAuth)
    window.addEventListener('storage', this.checkAuth)
  },
  beforeUnmount() {
    window.removeEventListener('auth-change', this.checkAuth)
    window.removeEventListener('storage', this.checkAuth)
  },
}
</script>

<style scoped>
.footer-wrapper {
  padding: 12px 0 20px;
  background: transparent;
  margin-top: auto;
}

.footer-card {
  background: #FFFFFF;
  border-radius: 24px;
  border: 1px solid #E2E8F0;
  box-shadow: 0 10px 40px rgba(15, 23, 42, 0.05);
  padding: 28px 36px 20px;
}

.footer-top {
  display: grid;
  grid-template-columns: 1.2fr 2fr;
  gap: 40px;
  align-items: start;
}

@media (max-width: 900px) {
  .footer-top {
    grid-template-columns: 1fr;
    gap: 28px;
  }
}

.brand-column {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.logo-box {
  display: flex;
  align-items: center;
  gap: 12px;
}

.logo-badge {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  background: #0F172A;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 4px 10px rgba(15, 23, 42, 0.15);
}

.logo-icon {
  color: #FFFFFF;
  font-size: 1.1rem;
}

.logo-text {
  font-size: 1.3rem;
  font-weight: 800;
  color: #0F172A;
  letter-spacing: -0.02em;
}

.brand-description {
  font-size: 0.88rem;
  color: #64748B;
  line-height: 1.5;
  max-width: 380px;
}

.social-links {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-top: 2px;
}

.social-icon {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #0F172A;
  font-size: 1.05rem;
  transition: all 0.2s ease;
}

.social-icon:hover {
  background: #F1F5F9;
  color: #0066FF;
  transform: translateY(-2px);
}

.links-columns {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 28px;
}

@media (max-width: 600px) {
  .links-columns {
    grid-template-columns: 1fr;
    gap: 20px;
  }
}

.link-group {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.group-title {
  font-size: 0.92rem;
  font-weight: 700;
  color: #0F172A;
  margin-bottom: 2px;
}

.link-group a {
  font-size: 0.88rem;
  color: #64748B;
  font-weight: 500;
  transition: color 0.2s ease;
}

.link-group a:hover {
  color: #0F172A;
}

.footer-divider {
  height: 1px;
  background: #F1F5F9;
  margin: 20px 0 16px;
}

.footer-bottom {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  font-size: 0.85rem;
  color: #64748B;
}

.copyright {
  font-weight: 500;
}

.legal-links {
  display: flex;
  align-items: center;
  gap: 20px;
}

.legal-links a {
  color: #64748B;
  font-weight: 500;
  transition: color 0.2s ease;
  text-decoration: underline;
  text-underline-offset: 3px;
  text-decoration-color: rgba(100, 116, 139, 0.4);
}

.legal-links a:hover {
  color: #0F172A;
  text-decoration-color: #0F172A;
}
</style>
