> Conteúdo adaptado de [Algebrica](https://algebrica.org/function-series/), CC BY-NC 4.0

# Séries de funções

Uma **série de funções** \(\sum f_n(x)\) associa a cada \(x\) uma série
numérica. Ela pode convergir em alguns pontos e divergir em outros; o conjunto
de convergência pode ser um intervalo, um conjunto disperso ou vazio. A questão
central é sempre: a convergência se comporta bem o suficiente para preservar
continuidade, diferenciabilidade e integrabilidade?

## Convergência pontual vs. uniforme

A convergência **pontual** fixa \(x\) primeiro e depois toma o limite em \(n\).
A convergência **uniforme** controla todos os \(x\) de uma só vez: para todo
\(\varepsilon > 0\) existe um \(N\) que funciona simultaneamente em todos os
pontos. Um limite uniforme de funções contínuas é contínuo; um limite pontual
pode não ser. A vítima padrão é \(\sum x^n\) em \([0,1]\): as somas parciais são
contínuas, mas o limite pontual dá um salto em \(x = 1\).

## O teste M de Weierstrass

Quando \(|f_n(x)| \le M_n\) para todo \(x\) e \(\sum M_n\) converge, a série
\(\sum f_n\) converge **absoluta e uniformemente**. Esse **teste M** é a
ferramenta principal: ele certifica a convergência uniforme sem nunca calcular a
função limite. Exemplo: \(\sum \sin(nx)/n^2\) é limitada por \(\sum 1/n^2\),
logo é uniformemente convergente em todo o \(\mathbb{R}\), de modo que sua soma
é contínua.

## Cálculo de limites uniformes

A convergência uniforme em \([a,b]\) autoriza a integração termo a termo e, com
derivadas uniformemente convergentes, autoriza a derivação termo a termo. As
séries de potências convergem uniformemente em todo subintervalo fechado do seu
intervalo de convergência, e é por isso que as regras termo a termo para séries
de potências não precisam de justificativa separada. As séries de Fourier
mostram o limite tênue: \(\sum \sin(nx)/n\) converge pontualmente, mas não
uniformemente perto do salto, e a derivação termo a termo falha nesse ponto.
