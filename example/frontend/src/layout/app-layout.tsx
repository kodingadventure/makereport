import { AppShell, Burger, Group, NavLink, Text } from "@mantine/core";
import { useDisclosure } from "@mantine/hooks";
import {
  IconFileText,
  IconGauge,
  IconLayoutDashboard,
  IconReceipt2,
  IconBuildingBank,
  IconCash,
} from "@tabler/icons-react";
import type { ReactNode } from "react";
import { Link as RouterLink, useLocation } from "react-router-dom";

interface NavItem {
  label: string;
  to: string;
  icon: typeof IconGauge;
}

const navItems: NavItem[] = [
  { label: "Dashboard", to: "/", icon: IconLayoutDashboard },
  { label: "Companies", to: "/companies", icon: IconBuildingBank },
  { label: "Invoices", to: "/invoices", icon: IconReceipt2 },
  { label: "Payments", to: "/payments", icon: IconCash },
  { label: "Templates", to: "/templates", icon: IconFileText },
  { label: "Designer", to: "/templates/designer", icon: IconFileText },
];

// Longest-prefix match so a nested route (e.g. "/templates/designer") only
// highlights its own nav item, not every ancestor prefix ("/templates") too.
function isNavActive(pathname: string, to: string): boolean {
  if (to === "/") return pathname === "/";
  if (pathname !== to && !pathname.startsWith(`${to}/`)) return false;
  return !navItems.some(
    (other) =>
      other.to !== to &&
      other.to.length > to.length &&
      (pathname === other.to || pathname.startsWith(`${other.to}/`)),
  );
}

export function AppLayout({ children }: { children: ReactNode }) {
  const [opened, { toggle }] = useDisclosure();
  const { pathname } = useLocation();

  return (
    <AppShell
      header={{ height: 60 }}
      navbar={{ width: 260, breakpoint: "sm", collapsed: { mobile: !opened } }}
      padding="md"
    >
      <AppShell.Header>
        <Group h="100%" px="md" justify="space-between">
          <Group>
            <Burger opened={opened} onClick={toggle} hiddenFrom="sm" size="sm" />
            <IconGauge size={28} />
            <Text fw={700} size="lg">
              MakeReport Example
            </Text>
          </Group>
        </Group>
      </AppShell.Header>

      <AppShell.Navbar p="md">
        {navItems.map(({ label, to, icon: Icon }) => (
          <NavLink
            key={to}
            label={label}
            leftSection={<Icon size={18} />}
            active={isNavActive(pathname, to)}
            renderRoot={(props) => <RouterLink to={to} {...props} />}
          />
        ))}
      </AppShell.Navbar>

      <AppShell.Main>{children}</AppShell.Main>
    </AppShell>
  );
}
