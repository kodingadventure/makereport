import { createTheme, type MantineColorsTuple } from "@mantine/core";

const violet: MantineColorsTuple = [
  "#f5f0ff",
  "#e3d6fb",
  "#c5aaf3",
  "#a67cec",
  "#8c56e5",
  "#7c3fe1",
  "#7434e0",
  "#6326c7",
  "#5720b3",
  "#4b199f",
];

export const theme = createTheme({
  primaryColor: "violet",
  colors: {
    violet,
  },
  defaultRadius: "md",
});
