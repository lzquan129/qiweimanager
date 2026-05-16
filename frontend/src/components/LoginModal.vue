<template>
  <div v-if="isVisible" class="login-modal-overlay">
    <div class="login-modal">
      <div class="login-header">
        <h2>账号登录</h2>
      </div>

      <form @submit.prevent="handleLogin" class="login-form">
        <div class="form-group">
          <label for="username">账号</label>
          <input id="username" v-model="username" type="text" placeholder="请输入账号" required />
        </div>

        <div class="form-group">
          <label for="password">密码</label>
          <input id="password" v-model="password" type="password" placeholder="请输入密码" required />
        </div>

        <div class="form-group">
          <label for="captcha">验证码</label>
          <div class="captcha-container">
            <input id="captcha" v-model="captcha" type="text" placeholder="请输入验证码" maxlength="4" required />
            <img :src="captchaImage" alt="验证码" @click="refreshCaptcha" class="captcha-image" />
          </div>
        </div>

        <!--<div class="checkbox-group">
          <label class="checkbox-label">
            <input v-model="rememberPassword" type="checkbox" />
            记住密码
          </label>
        </div>-->

        <div class="checkbox-group">
          <label class="checkbox-label">
            <input v-model="agreeTerms" type="checkbox" required />
            (勾选即代表同意)软件仅用于测试学习场景，不得用于非法途径
          </label>
        </div>

        <div class="form-actions">
          <button type="submit" class="login-btn" :disabled="!agreeTerms">
            登录
          </button>
          <a href="#" class="forgot-password" @click.prevent="handleForgotPassword">
            忘记密码？
          </a>
        </div>
      </form>

      <div v-if="errorMessage" class="error-message">
        {{ errorMessage }}
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import { SaveCallbackConfig, GetCallbackConfig } from '../../wailsjs/go/main/App.js';

const props = defineProps({
  isVisible: {
    type: Boolean,
    default: true
  }
});

const emit = defineEmits(['login-success', 'login-failed']);

const username = ref('');
const password = ref('');
const captcha = ref('');
const rememberPassword = ref(false);
const agreeTerms = ref(false);
const errorMessage = ref('');
const captchaImage = ref('');

// 生成简单的验证码
const generateCaptcha = () => {
  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789';
  let result = '';
  for (let i = 0; i < 4; i++) {
    result += chars.charAt(Math.floor(Math.random() * chars.length));
  }
  return result;
};

const captchaText = ref('');

const refreshCaptcha = () => {
  captchaText.value = generateCaptcha();
  // 创建简单的SVG验证码
  const svgCaptcha = `
    <svg width="100" height="40" xmlns="http://www.w3.org/2000/svg">
      <rect width="100%" height="100%" fill="#f0f0f0"/>
      <text x="10" y="25" font-family="Arial" font-size="20" fill="#333" 
            letter-spacing="8" transform="rotate(-5 10 25)">
        ${captchaText.value}
      </text>
      <path d="M0,20 Q50,10 100,30" stroke="#ddd" stroke-width="1" fill="none"/>
      <path d="M0,30 Q50,40 100,20" stroke="#ddd" stroke-width="1" fill="none"/>
    </svg>
  `;
  captchaImage.value = 'data:image/svg+xml;base64,' + btoa(svgCaptcha);
};

const handleLogin = async () => {
  // 验证码验证
  if (captcha.value.toUpperCase() !== captchaText.value.toUpperCase()) {
    errorMessage.value = '验证码错误，请重新输入';
    refreshCaptcha();
    return;
  }

  // 基础验证
  if (!username.value || !password.value) {
    errorMessage.value = '请输入账号和密码';
    return;
  }

  try {
    errorMessage.value = '';

    //const response = await fetch('https://crm.cxier.com/admin-api/system/auth/work-pw-login', {
    const response = await fetch('https://crm.yelangjiang.com/admin-api/system/auth/work-pw-login', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        username: username.value,
        password: password.value
      })
    });

    const result = await response.json();

    if (result.code === 0 && result.data) {
      // 登录成功
      const { userId, accessToken, refreshToken, expiresTime } = result.data;

      // 保存登录信息到本地存储
      localStorage.setItem('accessToken', accessToken);
      localStorage.setItem('refreshToken', refreshToken);
      localStorage.setItem('userId', userId.toString());
      localStorage.setItem('tokenExpires', expiresTime.toString());

      // 将accessToken保存到config.json的callbackToken字段
      try {
        // 先获取当前配置
        const currentConfig = await window.go.main.App.GetCallbackConfig();

        // 构建正确的CallbackConfig结构
        const callbackConfigData = {
          // 获取现有的callbackConfig或创建一个空对象
          ...(currentConfig && typeof currentConfig === 'object' && currentConfig.callbackConfig ? currentConfig.callbackConfig : {}),
          // 更新callbackToken字段
          callbackToken: accessToken,
          // 确保所有必需字段都存在
          callbackUrl: currentConfig && currentConfig.callbackConfig && currentConfig.callbackConfig.callbackUrl ? currentConfig.callbackConfig.callbackUrl : '',
          httpPort: currentConfig && currentConfig.callbackConfig && currentConfig.callbackConfig.httpPort ? currentConfig.callbackConfig.httpPort : '10001',
          enableCallback: currentConfig && currentConfig.callbackConfig && currentConfig.callbackConfig.enableCallback !== undefined ? currentConfig.callbackConfig.enableCallback : true,
          enableCloudAuth: currentConfig && currentConfig.callbackConfig && currentConfig.callbackConfig.enableCloudAuth !== undefined ? currentConfig.callbackConfig.enableCloudAuth : true,
          fileUploadUrl: currentConfig && currentConfig.callbackConfig && currentConfig.callbackConfig.fileUploadUrl ? currentConfig.callbackConfig.fileUploadUrl : '',
          deviceCode: currentConfig && currentConfig.callbackConfig && currentConfig.callbackConfig.deviceCode ? currentConfig.callbackConfig.deviceCode : ''
        };

        const jsonData = JSON.stringify(callbackConfigData);
        await SaveCallbackConfig(jsonData);
      } catch (err) {
        console.error('保存callbackToken失败:', err);
      }

      // 记住密码功能
      if (rememberPassword.value) {
        localStorage.setItem('rememberedUsername', username.value);
        localStorage.setItem('rememberedPassword', password.value);
      } else {
        localStorage.removeItem('rememberedUsername');
        localStorage.removeItem('rememberedPassword');
      }

      // 触发登录成功事件
      emit('login-success', {
        username: username.value,
        userId,
        accessToken,
        rememberPassword: rememberPassword.value
      });
    } else {
      // 登录失败
      errorMessage.value = result.msg || '登录失败，请检查账号密码';
      refreshCaptcha();
    }
  } catch (error) {
    console.error('登录请求失败:', error);
    errorMessage.value = '网络连接失败，请检查网络后重试';
    refreshCaptcha();
  }
};

const handleForgotPassword = () => {
  errorMessage.value = '请联系软件提供者重置密码';
};

// 加载记住的密码
const loadRememberedCredentials = () => {
  const rememberedUsername = localStorage.getItem('rememberedUsername');
  const rememberedPassword = localStorage.getItem('rememberedPassword');

  if (rememberedUsername && rememberedPassword) {
    username.value = rememberedUsername;
    password.value = rememberedPassword;
    rememberPassword.value = true;
  }
};

onMounted(() => {
  refreshCaptcha();
  loadRememberedCredentials();
});
</script>

<style scoped>
.login-modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 9999;
  animation: fadeIn 0.3s ease-out;
}

@keyframes fadeIn {
  from {
    opacity: 0;
  }

  to {
    opacity: 1;
  }
}

.login-modal {
  background: white;
  border-radius: 20px;
  padding: 50px 60px;
  width: 420px;
  box-shadow: 0 20px 40px rgba(0, 0, 0, 0.15);
  backdrop-filter: blur(10px);
  animation: slideUp 0.4s ease-out;
  position: relative;
  overflow: hidden;
}

.login-modal::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 4px;
  background: linear-gradient(90deg, #667eea, #764ba2);
}

@keyframes slideUp {
  from {
    transform: translateY(30px);
    opacity: 0;
  }

  to {
    transform: translateY(0);
    opacity: 1;
  }
}

.login-header h2 {
  margin: 0 0 40px 0;
  text-align: center;
  color: #2c3e50;
  font-size: 28px;
  font-weight: 700;
  background: linear-gradient(135deg, #667eea, #764ba2);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.login-form {
  width: 100%;
  text-align: left;
  margin: 0;
  padding: 0;
}

.form-group {
  margin-bottom: 20px;
  text-align: left;
  margin-left: 0;
  padding-left: 0;
}

.form-group label {
  display: block;
  margin-bottom: 8px;
  color: #333;
  font-size: 14px;
  font-weight: 500;
  text-align: left;
  width: 40px;
}

.form-group input[type="text"] {
  width: 100%;
  padding: 15px 18px;
  border: 2px solid #e8ecf0;
  border-radius: 12px;
  font-size: 16px;
  box-sizing: border-box;
  text-align: left;
  display: block;
  margin-left: -3px;
  transition: all 0.3s ease;
  background: #f8fafb;
}

.form-group input[type="password"] {
  width: 100%;
  padding: 15px 18px;
  border: 2px solid #e8ecf0;
  border-radius: 12px;
  font-size: 16px;
  box-sizing: border-box;
  text-align: left;
  display: block;
  margin: 0;
  transition: all 0.3s ease;
  background: #f8fafb;
}

.form-group input[type="text"]:focus,
.form-group input[type="password"]:focus {
  outline: none;
  border-color: #667eea;
  background: white;
  box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.1);
  transform: translateY(-1px);
}

.form-group input[type="text"]:hover,
.form-group input[type="password"]:hover {
  border-color: #667eea;
  background: white;
}

.captcha-group {
  text-align: left;
}

.captcha-container {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
}

.captcha-container input {
  flex: 1;
  min-width: 0;
}

.captcha-image {
  height: 48px;
  cursor: pointer;
  border: 2px solid #e8ecf0;
  border-radius: 12px;
  background: linear-gradient(135deg, #f8fafb, #e8ecf0);
  flex-shrink: 0;
  transition: all 0.3s ease;
}

.captcha-image:hover {
  border-color: #667eea;
  transform: scale(1.05);
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.2);
}

.checkbox-group {
  display: flex;
  align-items: flex-start;
  justify-content: flex-start;
}

.checkbox-group label {
  display: block;
  margin-bottom: 8px;
  color: #333;
  font-size: 14px;
  font-weight: 500;
  text-align: left;
  width: auto;
}

.checkbox-label {
  display: flex;
  align-items: flex-start;
  cursor: pointer;
  font-size: 15px;
  color: #5a6c7d;
  text-align: left;
  line-height: 1.5;
  transition: color 0.3s ease;
  width: 100%;
  box-sizing: border-box;
}

.checkbox-label:hover {
  color: #667eea;
}

.checkbox-label input[type="checkbox"] {
  margin-right: 8px;
  width: auto;
}

.form-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 30px;
}

.login-btn {
  background: linear-gradient(135deg, #667eea, #764ba2);
  color: white;
  border: none;
  padding: 16px 40px;
  border-radius: 12px;
  cursor: pointer;
  font-size: 16px;
  font-weight: 600;
  width: 150px;
  transition: all 0.3s ease;
  box-shadow: 0 4px 15px rgba(102, 126, 234, 0.3);
  position: relative;
  overflow: hidden;
}

.login-btn::before {
  content: '';
  position: absolute;
  top: 0;
  left: -100%;
  width: 100%;
  height: 100%;
  background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.2), transparent);
  transition: left 0.5s;
}

.login-btn:hover:not(:disabled)::before {
  left: 100%;
}

.login-btn:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(102, 126, 234, 0.4);
}

.login-btn:hover:not(:disabled) {
  background: #40a9ff;
}

.login-btn:disabled {
  background: #ccc;
  cursor: not-allowed;
}

.forgot-password {
  color: #1890ff;
  text-decoration: none;
  font-size: 14px;
}

.forgot-password:hover {
  text-decoration: underline;
}

.error-message {
  color: #ff4d4f;
  text-align: center;
  margin-top: 10px;
  font-size: 14px;
}

.checkmark {
  display: inline-block;
  width: 18px;
  height: 18px;
  border: 2px solid #e8ecf0;
  border-radius: 4px;
  margin-right: 10px;
  position: relative;
  transition: all 0.3s ease;
  background: white;
}

.checkbox-label:hover .checkmark {
  border-color: #667eea;
}

.checkbox-label input[type="checkbox"]:checked+.checkmark {
  background: linear-gradient(135deg, #667eea, #764ba2);
  border-color: #667eea;
}

.checkbox-label input[type="checkbox"]:checked+.checkmark::after {
  content: '✓';
  position: absolute;
  top: 0;
  left: 3px;
  color: white;
  font-size: 12px;
  font-weight: bold;
  width: 100%;
}
</style>