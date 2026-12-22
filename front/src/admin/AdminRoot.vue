<script setup>
import {
  NConfigProvider,
  NDialogProvider,
  NMessageProvider,
  dateZhCN,
  zhCN,
} from "naive-ui";
import "./styles.css";

const themeOverrides = {
  common: {
    primaryColor: "#ff6fa5",
    primaryColorHover: "#ff8fbd",
    primaryColorPressed: "#e14b8a",
    primaryColorSuppl: "#ff8fbd",
    infoColor: "#ff6fa5",
    infoColorHover: "#ff8fbd",
    infoColorPressed: "#e14b8a",
    infoColorSuppl: "#ff8fbd",
    successColor: "#dd4a86",
    successColorHover: "#ff6fa5",
    successColorPressed: "#c73e78",
    successColorSuppl: "#ff6fa5",
    warningColor: "#b07a1f",
    warningColorHover: "#c98c2a",
    warningColorPressed: "#966415",
    warningColorSuppl: "#c98c2a",
    errorColor: "#d9436b",
    errorColorHover: "#e85a80",
    errorColorPressed: "#c23358",
    errorColorSuppl: "#e85a80",
    textColorBase: "#2a1b2e",
    textColor1: "#2a1b2e",
    textColor2: "#4c3b50",
    textColor3: "#8a7388",
    textColorDisabled: "#b8a3b8",
    placeholderColor: "#b39bb3",
    placeholderColorDisabled: "#c9b8c9",
    borderColor: "#f0c9dc",
    borderColorHover: "#ff8fbd",
    borderColorPressed: "#e14b8a",
    borderColorFocus: "#ff6fa5",
    dividerColor: "#f6d9e7",
    hoverColor: "#ffeef6",
    pressedColor: "#ffe2ee",
    bodyColor: "#fff7fb",
    cardColor: "#ffffff",
    modalColor: "#ffffff",
    popoverColor: "#ffffff",
    tableColor: "#ffffff",
    tableHeaderColor: "#fff0f7",
    tableColorHover: "#fff5fa",
    tableBorderColor: "#f3d3e2",
    inputColor: "#ffffff",
    inputColorDisabled: "#faf3f7",
    actionColor: "#fff0f7",
    tagColor: "#ffe2ee",
    borderRadius: "6px",
    borderRadiusSmall: "4px",
    boxShadow1: "0 2px 8px rgba(150, 65, 110, 0.1)",
    boxShadow2: "0 6px 18px rgba(150, 65, 110, 0.14)",
    boxShadow3: "0 8px 24px rgba(150, 65, 110, 0.18)",
    closeIconColor: "#6f5573",
    closeIconColorHover: "#dd4a86",
    scrollbarColor: "rgba(255, 111, 165, 0.35)",
    scrollbarColorHover: "rgba(255, 111, 165, 0.55)",
  },
  Layout: {
    color: "#fff7fb",
    textColor: "#2a1b2e",
    headerColor: "#ffffff",
    headerBorderColor: "#f6d3e3",
    siderColor: "#241a2e",
    siderBorderColor: "#241a2e",
    siderToggleBarColor: "#241a2e",
    siderToggleIconColor: "#ffd0e4",
  },
  Menu: {
    itemTextColorActive: "#ff9ac4",
    itemTextColorActiveHover: "#ffb6d4",
    itemIconColorActive: "#ff9ac4",
    itemIconColorActiveHover: "#ffb6d4",
    itemColorActive: "rgba(255, 111, 165, 0.18)",
    itemColorActiveHover: "rgba(255, 111, 165, 0.26)",
    arrowColorActive: "#ff9ac4",
    arrowColorActiveHover: "#ffb6d4",
  },
  DataTable: {
    thColor: "#fff0f7",
    thTextColor: "#2a1b2e",
    tdColor: "#ffffff",
    tdTextColor: "#2a1b2e",
    borderColor: "#f3d3e2",
    tdColorHover: "#fff5fa",
  },
  Card: {
    borderColor: "#f6d3e3",
    titleTextColor: "#2a1b2e",
  },
  Input: {
    color: "#ffffff",
    colorFocus: "#ffffff",
    border: "1px solid #f0c9dc",
    borderHover: "1px solid #ff8fbd",
    borderFocus: "1px solid #ff6fa5",
    boxShadowFocus: "0 0 0 2px rgba(255, 111, 165, 0.16)",
  },
};
</script>

<template>
  <n-config-provider
    :locale="zhCN"
    :date-locale="dateZhCN"
    :theme-overrides="themeOverrides"
  >
    <n-message-provider>
      <n-dialog-provider>
        <RouterView />
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>
