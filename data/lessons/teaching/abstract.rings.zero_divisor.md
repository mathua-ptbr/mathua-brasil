# Divisores de zero e cancelamento

**Divisor de zero:** Em um anel, um elemento não nulo $a$ é um divisor de zero se algum $b$ não nulo satisfaz $ab = 0$ ou $ba = 0$. A definição exclui o próprio 0: o ponto é que um elemento não nulo é anulado.

## Quando um produto de elementos não nulos é zero

Nos inteiros, um produto de números não nulos nunca é zero, mas essa propriedade é especial. Em $Z_n$, o produto $ab$ é zero módulo $n$ sempre que $n$ divide o produto comum, mesmo quando nem $a$ nem $b$ é zero módulo $n$. Isso acontece exatamente quando $a$ e $b$ compartilham, entre si, um fator com $n$.

## Resolvido: divisores de zero em Z_4 e Z_6

1. Em $Z_4$, $2 \cdot 2 = 4 = 0$, então 2 é um divisor de zero. Os elementos 1 e 3 são unidades, logo 2 é o único divisor de zero não nulo.
2. Em $Z_6$, $2 \cdot 3 = 6 = 0$, então tanto 2 quanto 3 são divisores de zero, e 4 também é.
3. Em um corpo como $Z_7$, tal produto não existe, porque todo elemento não nulo tem um inverso.

## Sem divisores de zero, há cancelamento

A lei do cancelamento, $ab = ac$ com $a \neq 0$ implica $b = c$, vale precisamente quando não há divisores de zero. Subtraia para obter $a(b - c) = 0$; ou $b - c = 0$, ou $a$ anula um elemento não nulo. Assim, um anel em que o cancelamento é válido é exatamente um anel sem divisores de zero, e é por isso que os domínios de integridade são os contextos em que a aritmética familiar é legítima.
