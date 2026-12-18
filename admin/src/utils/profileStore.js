import { reactive } from "vue";

// 后台布局与个人资料页共享的展示信息，编辑资料后可即时同步到顶栏。
export const profileStore = reactive({
  avatar: "",
  nickname: "",
});
