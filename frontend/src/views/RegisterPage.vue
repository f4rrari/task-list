<template>
  <div class="page">
    <el-card class="card">
      <h2>注册</h2>

      <el-form label-width="70px">
        <el-form-item label="用户名">
          <el-input v-model="username" />
        </el-form-item>

        <el-form-item label="密码">
          <el-input v-model="password" type="password" show-password />
        </el-form-item>

        <el-button type="primary" @click="handleRegister">注册</el-button>
        <el-button @click="router.push('/login')">去登录</el-button>
      </el-form>
    </el-card>
  </div>
</template>

<script setup>
import { ref } from "vue";
import { useRouter } from "vue-router";
import { ElMessage } from "element-plus";
import { register } from "../api/auth";

const router = useRouter();
const username = ref("");
const password = ref("");

const handleRegister = async () => {
  try {
    await register({
      username: username.value,
      password: password.value,
    });

    ElMessage.success("注册成功");
    router.push("/login");
  } catch (error) {
    ElMessage.error(error.response?.data?.error || "注册失败");
  }
};
</script>

<style scoped>
.page {
  min-height: 100vh;
  display: flex;
  justify-content: center;
  align-items: center;
  background: #f5f7fa;
}

.card {
  width: 420px;
}
</style>