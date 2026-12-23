# Decompondo uma função

**Decomposição:** escrever uma função $h$ como uma composição $h(x) = f(g(x))$, escolhendo uma função externa $f$ e uma função interna $g$. É a composição ao contrário, e a decomposição não é única.

## Composição ao contrário

Para decompor, procure a operação mais externa: a última coisa feita com a entrada. Essa operação se torna $f$, e tudo o que está dentro dela se torna $g$. Para $h(x) = (x+1)^2$, elevar ao quadrado é a operação mais externa, então $f(u) = u^2$ e $g(x) = x+1$.

## Resolvido: (x + 1)^2

1. Identifique a operação externa: elevar ao quadrado.
2. Defina $f(u) = u^2$ e $g(x) = x + 1$.
3. Verifique: $f(g(x)) = (x+1)^2 = h(x)$.

## Mais de uma decomposição válida

A mesma $h$ pode ser decomposta de várias maneiras. $(x+1)^2$ também é $f(g(x))$ com $f(u) = u$ e $g(x) = (x+1)^2$, ou com $f(u) = (u+1)^2$ e $g(x) = x$. A decomposição útil nomeia uma função externa genuinamente mais simples, e é por isso que as regras de derivada e de integral são enunciadas em termos de uma função interna.

Uma boa verificação é compor o par proposto e comparar os domínios, não apenas as fórmulas. Cancelar ou simplificar dentro de $g$ pode perder um valor que a $h$ original excluía, então a decomposição só é válida onde tanto a expressão interna quanto a função externa estão definidas.
