"use strict";

const fs = require("fs");

// 纯 JS 读取 PE 节表，供未安装 node-lief 的 Windows 环境定位 Bun 数据节。
function readPeSections(binaryPath) {
  const fd = fs.openSync(binaryPath, "r");
  try {
    const head = Buffer.alloc(65536);
    const n = fs.readSync(fd, head, 0, head.length, 0);
    if (n < 0x40 || head[0] !== 0x4d || head[1] !== 0x5a) return null;
    const peOff = head.readUInt32LE(0x3c);
    if (peOff + 24 > n || head.toString("ascii", peOff, peOff + 4) !== "PE\0\0") return null;
    const sectionCount = head.readUInt16LE(peOff + 6);
    const optSize = head.readUInt16LE(peOff + 20);
    const tableOff = peOff + 24 + optSize;
    if (tableOff + sectionCount * 40 > n) return null;
    const sections = [];
    for (let i = 0; i < sectionCount; i++) {
      const off = tableOff + i * 40;
      const name = head.toString("ascii", off, off + 8).replace(/\0+$/, "");
      const size = head.readUInt32LE(off + 16);
      const offset = head.readUInt32LE(off + 20);
      sections.push({ name, offset, size });
    }
    return { format: "PE", sections: () => sections };
  } finally {
    fs.closeSync(fd);
  }
}

module.exports = { readPeSections };
