<template>
  <div class="page">
    <div class="box">
      <h2>登录</h2>

      <input v-model="username" placeholder="用户名" />
      <input v-model="password" type="password" placeholder="密码" />

      <button @click="handleLogin">登录</button>
    </div>
  </div>
</template>

<script setup>
import { ref } from "vue";
import { login } from "../api/auth";
import { useRouter } from "vue-router";

const router = useRouter();

const username = ref("");
const password = ref("");

const handleLogin = async () => {
  try {
    const res = await login({
      username: username.value,
      password: password.value,
    });

    localStorage.setItem("token", res.token);

    alert("登录成功");

    router.push("/tasks");
  } catch (err) {
    console.error(err);
    alert(err.response?.data?.error || "登录失败");
  }
};
</script>

<style>
.page {
  height: 100vh;
  display: flex;
  justify-content: center;
  align-items: center;
}

.box {
  border: 1px solid #ccc;
  padding: 20px;
}
</style>