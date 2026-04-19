import request from "./request";

export function getTasks() {
  return request({
    url: "/api/tasks",
    method: "get",
  });
}

export function createTask(data) {
  return request({
    url: "/api/tasks",
    method: "post",
    data,
  });
}

export function deleteTask(id) {
  return request({
    url: `/api/tasks/${id}`,
    method: "delete",
  });
}