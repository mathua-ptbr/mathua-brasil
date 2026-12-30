# Jogos coalicionais com utilidade transferível

Um jogo coalicional com utilidade transferível (UT) atribui um valor real a cada coalizão de jogadores sob a hipótese de que a utilidade pode ser livremente dividida e transferida dentro de uma coalizão. Diferentemente dos jogos não cooperativos, o foco está no que os grupos podem alcançar juntos e em como o excedente pode ser repartido. A função característica e seus valores sobre as coalizões determinam a estabilidade do núcleo, o valor de Shapley e outros conceitos de solução cooperativa.

## Valores da função característica

Um jogo de UT é especificado por sua função característica $v\colon2^N\to\mathbb{R}$ com $v(\varnothing)=0$, em que $v(S)$ é o pagamento total que a coalizão $S$ pode garantir a seus membros. Para um jogo com
$$v(S)=a|S|+b\binom{|S|}{2},$$
uma coalizão de $k$ jogadores tem $k$ membros e $k(k-1)/2$ pares não ordenados, de modo que seu valor é $ak+bk(k-1)/2$. Por exemplo, com $a=20$, $b=6$ e $k=4$, o valor é $20(4)+6(6)=80+36=116$. A função codifica tanto as contribuições individuais quanto as sinergias dentro das coalizões.

## Jogos de custo e economias de custo de coalizão

Em um jogo de custo com UT, uma coalizão $S$ incorre em custo $c(S)=F+m|S|$, em que $F$ é um custo fixo e $m$ é um custo marginal constante por membro. Se $k$ jogadores agem separadamente, cada um paga $F+m$, totalizando $k(F+m)$, enquanto uma única coalizão paga $F+mk$. A economia decorrente da cooperação é
$$k(F+m)-(F+mk)=(k-1)F.$$
Por exemplo, com $F=100$, $m=15$ e $k=5$, os custos separados totalizam $5(115)=575$, enquanto a coalizão custa $100+75=175$, uma economia de $400=(5-1)100$.

## Coalizões e o conjunto das partes

Um jogo com $n$ jogadores tem $2^n$ subconjuntos em seu conjunto das partes, incluindo o conjunto vazio, e $2^n-1$ coalizões não vazias. Se $k$ jogadores são distinguidos e todos devem ser incluídos, os $n-k$ jogadores restantes entram ou saem independentemente, o que dá
$$2^{n-k}$$
coalizões contendo todos os jogadores distinguidos. Por exemplo, com $n=7$ jogadores e $k=3$ jogadores distinguidos, há $2^{7-3}=16$ coalizões contendo todos os três. A formação de coalizões é, portanto, combinatória antes mesmo de qualquer condição de estabilidade ser imposta.

## Definição

Seja $N=\{1,\dots,n\}$ um conjunto finito de jogadores. Um jogo coalicional com utilidade transferível é uma função $v\colon2^N\to\mathbb{R}$ com $v(\varnothing)=0$, em que $v(S)$ é o pagamento total disponível à coalizão $S$ quando seus membros cooperam. Imputações, o núcleo, o valor de Shapley e o nucleolus são conceitos de solução definidos a partir de $v$. Utilidade transferível significa que, dentro de $S$, o total $v(S)$ pode ser dividido entre os membros em proporções arbitrárias.

## Dedução

O conjunto das partes de $N$ contém $\sum_{j=0}^n\binom{n}{j}=2^n$ subconjuntos pelo teorema binomial. Removendo o conjunto vazio, restam $2^n-1$ coalizões não vazias. Se $K\subseteq N$ tem tamanho $k$ e toda coalizão contada deve conter $K$, escolha qualquer subconjunto dos $n-k$ jogadores restantes; há $2^{n-k}$ tais subconjuntos, e acrescentar $K$ dá uma coalizão distinta contendo todo o $K$. Para valores aditivos mais parcelas de pares, uma coalizão de tamanho $k$ tem $k$ singletons e $\binom{k}{2}=k(k-1)/2$ pares, de modo que somar os coeficientes fornece a fórmula de avaliação apresentada.

## Exemplo resolvido

Um jogo de UT com três jogadores tem $a=10$ e $b=4$, logo $v(S)=10|S|+4\binom{|S|}{2}$. Então $v(\{1\})=10$, $v(\{1,2\})=20+4=24$ e $v(\{1,2,3\})=30+4(3)=42$. O jogo tem $2^3=8$ subconjuntos e 7 coalizões não vazias. Se os jogadores 1 e 2 são distinguidos, as coalizões que contêm ambos são $\{1,2\}$ e $\{1,2,3\}$, o que dá $2^{3-2}=2$ coalizões.

## Contraexemplo

Nem toda função sobre subconjuntos é um jogo com utilidade transferível com a interpretação pretendida. Uma função com $v(\varnothing)>0$ não atribui zero à coalizão vazia e é excluída pela definição. Além disso, acrescentar um jogador pode reduzir o valor de uma coalizão em um jogo não monotônico, por exemplo se $v(\{1,2\})=10$ mas $v(\{1,2,3\})=4$; tal sinergia negativa é permitida em jogos de UT em geral, mas deve ser levada em conta ao verificar propriedades do núcleo ou de Shapley.

### Erro comum

Os estudantes frequentemente contam pares não ordenados incorretamente como $\binom{k}{2}=k^2$ ou esquecem de excluir a coalizão vazia ao contar coalizões. Use $k(k-1)/2$ para pares não ordenados e lembre-se de que as contagens de coalizões geralmente partem de $2^n$ incluindo o vazio ou $2^n-1$ excluindo-o.

## Conceitos relacionados

Esta aula se baseia em Jogos na forma normal e matrizes de pagamento e em Conjuntos das partes e contagem de subconjuntos. Ela fornece a base para Imputações e o núcleo de um jogo coalicional, Valor de Shapley e contribuições marginais, Jogos hedônicos e estabilidade de estruturas de coalizão e Mecanismos de Vickrey-Clarke-Groves.
