import packageJson from "../../package.json";

const currentYear = new Date().getFullYear();

export const APP_CONFIG = {
  name: "FORANG",
  version: packageJson.version,
  copyright: `© ${currentYear}, FORANG.`,
  meta: {
    title: "FORANG — selfmainpenetration testingcontrolplatform",
    description: "LLM driverofautonomous penetration testing systemcontrolplatform",
  },
};
