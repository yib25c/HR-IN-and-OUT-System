<template>
  <SideBar>
    <div class="login-page" style="text-align: center; margin-top: 60px">
      <img
        src="https://upload.wikimedia.org/wikipedia/zh/thumb/8/83/Taiwan_Semiconductor_Manufacturing_Co_logo.svg/1200px-Taiwan_Semiconductor_Manufacturing_Co_logo.svg.png"
        alt="TSMC Logo"
        style="max-width: 100px; max-height: 100px"
        class="login-icon"
      />
      <h2>Login</h2>
      <v-text-field
        clearable
        label="E-mail"
        variant="outlined"
        class="centered-input"
        v-model="email"
      />
      <v-text-field
        type="password"
        autocomplete="current-password"
        clearable
        label="Password"
        variant="outlined"
        v-model="password"
        class="centered-input"
        @keyup.enter="login"
      />
      <p v-if="errorMessage" role="alert" class="error-message">{{ errorMessage }}</p>

      <v-btn variant="tonal" @click="login"> Submit </v-btn>
    </div>
  </SideBar>
</template>

<script setup>
import api from "@/api";
import { ref } from "vue";
import { useRouter } from "vue-router";
import { saveSession } from "@/session";

const email = ref("");
const password = ref("");
const errorMessage = ref("");

const router = useRouter();

async function login() {
  errorMessage.value = "";
  try {
    const response = await api.post("/auth/login", {
      email: email.value,
      password: password.value,
    });

    saveSession(response.data.token, response.data.user);
    password.value = "";
    router.push("/today");
  } catch (err) {
    const messages = {
      401: "Incorrect email or password.",
      429: "Too many failed attempts. Please try again in 15 minutes.",
    };
    errorMessage.value =
      messages[err.response?.status] || "Could not sign in. Please try again later.";
  }
}
</script>

<style scoped>
h2 {
  margin: 10px auto;
  font-size: 30px;
}

.error-message {
  color: #b00020;
  margin-bottom: 12px;
}

.login-page {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin-top: 0px;
}
.centered-input {
  max-width: 500px;
  width: 100%;
  margin: 0 auto;
}
</style>
