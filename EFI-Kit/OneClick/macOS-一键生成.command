#!/bin/bash
# Keep the launch directory independent of Terminal's working directory.
CDPATH=
case "$0" in
  */*) here=${0%/*} ;;
  *)   here=. ;;
esac
program=./Kit/FA608PM-macOS
if ! cd -P -- "${here:-/}"; then
  rc=3
  printf '%s\n' '无法进入脚本目录。请完整解压到有读写权限的本地目录。' >&2
elif [[ ! -f "$program" ]]; then
  rc=2
  printf '%s\n' '未找到 Kit/FA608PM-macOS。请完整解压压缩包，保留脚本与 Kit 文件夹的相对位置。' >&2
elif [[ ! -x "$program" ]]; then
  rc=126
  printf '%s\n' 'Kit/FA608PM-macOS 缺少执行权限。请用 macOS 自带的归档实用工具重新解压，并检查文件权限。' >&2
else
  "$program"
  rc=$?
  if [[ $rc -ne 0 ]]; then
    printf '\n生成失败，退出码为 %s。请先查看上方提示。\n' "$rc" >&2
    printf '%s\n' '请完整解压到可写目录，并确认你有权限运行 Kit/FA608PM-macOS。' >&2
  fi
fi

if [[ ${FA608PM_TEST:-} != 1 && -t 0 ]]; then
  printf '\n按回车键结束。'
  IFS= read -r _key
fi
exit "$rc"
