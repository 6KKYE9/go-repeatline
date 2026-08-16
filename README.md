# go-repeatline

造测试数据、批量生成重复样本，或者把一条命令的输出摊成 N 倍——手动复制粘贴又慢又容易少一两条。

```bash
printf 'a\nb\n' | go-repeatline -n 3        # 每行重复 3 次
seq 1 3 | go-repeatline -sep ','            # 1,1,1 / 2,2,2 / 3,3,3
cat log | go-repeatline -only '^ERROR' -n 2 # 只把 ERROR 行翻倍，其余不动
```

## 用法

```bash
go-repeatline [选项] < 文本
  -n 2      每行重复几次
  -sep ""   用分隔符把同一行多次拼成一行；留空则每行各占一行
  -only ""  只重复匹配该正则的行，其余原样输出
```

从标准输入读，结果打到标准输出。

## 用得着的场景

`-only` 是我加给自己用的：有时候只想把某些关键行（比如报错）复制一份方便对比，普通行保持原样，加个正则就行。

`-sep` 跟 `-n` 配合能把一列摊平，造 CSV 的重复字段挺方便。

## 当库用

`Repeat(lines, n)` 每行重复，`RepeatSep(lines, n, sep)` 拼行，`RepeatReader(r, w, n, sep, re)` 流式处理。
