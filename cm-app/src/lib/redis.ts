type InstanceType = {
  ID: number;
  CPU: string;
  RAM: string;
  Order: number;
};

export function redisMaxConnections(instance?: InstanceType) {
  if (!instance) {
    return 500;
  }

  const ram = instance.RAM.trim().toLowerCase();
  const size = Number.parseFloat(ram);

  if (Number.isNaN(size)) {
    return 500;
  }

  const memoryMi = ram.endsWith("gi") ? size * 1024 : size;

  if (memoryMi <= 256) {
    return 500;
  }
  if (memoryMi <= 512) {
    return 1000;
  }
  if (memoryMi <= 1024) {
    return 2000;
  }
  if (memoryMi <= 2048) {
    return 4000;
  }
  return 8000;
}
