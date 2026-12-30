# Compacidade

**Conjunto compacto:** Um conjunto $K$ é compacto se toda cobertura aberta de $K$ tem uma subcobertura finita. Conjuntos compactos se comportam como conjuntos finitos: imagens contínuas permanecem compactas e, em $\mathbb{R}^n$, compacidade é apenas fechado mais limitado.

## Definição de conjuntos compactos

Cubra [0, 1] pelos abertos $U_n = (-1, 1 - 1/n)$ juntamente com $V = (1/2, 2)$:

1. Todo $x$ abaixo de 1 está em algum $U_n$ assim que $1 - 1/n$ ultrapassa $x$; pontos próximos de 1 estão em $V$.
2. Tome $N$ com $1 - 1/N$ acima de 1/2; então $U_N$ mais $V$ já cobrem todo o [0, 1].
3. Logo, essa cobertura arbitrária tem uma subcobertura finita com 2 conjuntos, como a definição exige.

Assim, compacidade significa que nenhuma cobertura pode forçar infinitos conjuntos a fazerem trabalho essencial: finitamente muitos sempre bastam.

## Teorema de Heine-Borel

Teste se $(0, 1]$ é compacto em $\mathbb{R}$:

1. Verifique a limitação: $(0, 1]$ está contido em $[-1, 2]$, então é limitado.
2. Verifique a condição de fechado: 0 é um ponto de acumulação (tome $1/n$), mas 0 está faltando, então não é fechado.
3. Heine-Borel diz que compacto precisa das duas condições, então $(0, 1]$ não é compacto.

Assim, em $\mathbb{R}^n$ a condição abstrata de cobertura se reduz a duas verificações concretas: fechado e limitado, nada mais.

## Exemplos e não exemplos

Classifique quatro conjuntos com o teste de duas verificações:

1. [0, 1]: fechado e limitado, então compacto.
2. $(0, 1)$: limitado mas não fechado, então não é compacto.
3. $\mathbb{R}$: fechado mas não limitado, então não é compacto.
4. [0, 1] união [2, 3]: uma união finita de conjuntos compactos, fechada e limitada, então compacta.

Assim, a abertura falha na condição de fechado, a ilimitação falha na condição de limitado, e uniões finitas de conjuntos compactos permanecem compactas.
