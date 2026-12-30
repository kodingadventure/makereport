import { MantineProvider, type MantineColorScheme, type MantineProviderProps } from "@mantine/core";
import { useColorScheme } from "@mantine/hooks";

type DesignerMantineProviderProps = Omit<
  MantineProviderProps,
  "defaultColorScheme" | "forceColorScheme"
> & {
  /** The host's `colorScheme`; null is the widget's own default, light. */
  colorScheme: MantineColorScheme | null;
};

/**
 * MantineProvider driven by the host's `colorScheme`. Mantine reads
 * `defaultColorScheme` only once, when the provider mounts, so a later change
 * to "auto" would be ignored: resolve "auto" here and force the result.
 */
export function DesignerMantineProvider({ colorScheme, ...props }: DesignerMantineProviderProps) {
  const systemScheme = useColorScheme("light", { getInitialValueInEffect: false });
  const forced = colorScheme === "auto" ? systemScheme : (colorScheme ?? undefined);
  return <MantineProvider {...props} defaultColorScheme="light" forceColorScheme={forced} />;
}
