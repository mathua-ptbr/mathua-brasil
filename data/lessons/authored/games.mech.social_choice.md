# Regras de escolha social e paradoxo de Condorcet

A teoria da escolha social estuda como as preferências individuais são agregadas em uma decisão coletiva. Uma função de bem-estar social ordena as alternativas para cada perfil de ordenações individuais, enquanto uma função de escolha social seleciona uma única alternativa. A votação por maioria é intuitiva, mas pode entrar em ciclos: o paradoxo de Condorcet mostra que a preferência majoritária par a par pode ser intransitiva mesmo quando cada eleitor é perfeitamente racional.

## Disputas majoritárias par a par

Com $m$ alternativas, há $\binom{m}{2}=m(m-1)/2$ pares não ordenados a comparar pela regra da maioria. Por exemplo, com $m=4$ alternativas há 6 disputas par a par: cada uma das quatro alternativas é comparada com as outras três, mas cada comparação é contada uma única vez. Um vencedor de Condorcet é uma alternativa que vence todas as outras alternativas na votação majoritária par a par. Um ciclo de Condorcet ocorre quando a relação majoritária par a par tem um ciclo direcionado como $A\succ B\succ C\succ A$.

## Contagem de Borda e pontuação posicional

Em uma eleição por contagem de Borda com $m$ candidatos, cada eleitor atribui $m-1$ pontos ao primeiro lugar, $m-2$ ao segundo e assim por diante até 0 para o último. O candidato classificado na posição $r$ a partir do topo recebe
$$m-r$$
pontos daquele eleitor. Por exemplo, com $m=5$ candidatos, as posições recebem 4,3,2,1,0 pontos, de modo que o candidato classificado em $r=2$ recebe $5-2=3$ pontos. Somando sobre os eleitores, obtém-se a pontuação de Borda de cada candidato, e o maior escore vence. A contagem de Borda pode selecionar um vencedor diferente da pluralidade ou da maioria par a par.

## Margens de Condorcet a partir de um perfil de preferências

Suponha que um perfil com três alternativas tenha $a$ por cento classificando $A\succ B\succ C$, $b$ por cento classificando $B\succ C\succ A$ e $c$ por cento classificando $C\succ A\succ B$, com $a+b+c=100$. Em uma disputa par a par entre $A$ e $B$, os eleitores do primeiro e do terceiro tipos preferem $A$ a $B$, enquanto os eleitores do segundo tipo preferem $B$ a $A$. Assim, a margem majoritária de $A$ sobre $B$ é
$$(a+c)-b.$$
Por exemplo, com $a=40$, $b=35$ e $c=25$, $A$ vence $B$ por $40+25-35=30$ pontos percentuais. Esse perfil é um ciclo de Condorcet: $A$ vence $B$, $B$ vence $C$ e $C$ vence $A$.

## Definição

Seja $N$ um conjunto finito de eleitores e $X$ um conjunto finito de pelo menos duas alternativas. Cada eleitor $i$ tem uma relação de preferência estrita $\succ_i$ sobre $X$. Um perfil é uma tupla $(\succ_i)_{i\in N}$. Uma função de bem-estar social associa cada perfil a uma ordenação fraca ou estrita de $X$; uma função de escolha social associa cada perfil a uma alternativa vencedora. A regra da maioria declara $x\succ_M y$ se mais eleitores classificam $x$ acima de $y$ do que classificam $y$ acima de $x$. Um vencedor de Condorcet é uma alternativa que derrota todas as outras alternativas sob a regra da maioria.

## Dedução

Para qualquer par de alternativas, os eleitores se dividem entre os que preferem a primeira, os que preferem a segunda e, possivelmente, eleitores indiferentes, se preferências fracas forem permitidas. Com preferências estritas e sem empates na contagem, o vencedor majoritário é aquele com mais da metade dos votos. No perfil cíclico de três tipos, conte $A$ contra $B$: os tipos 1 e 3 colocam $A$ acima de $B$ e o tipo 2 coloca $B$ acima de $A$, então o apoio a $A$ é $a+c$ e o apoio a $B$ é $b$, dando margem $a+c-b$. Fazendo o mesmo para $B$ contra $C$, obtém-se $b+a-c$, e para $C$ contra $A$, obtém-se $c+b-a$. Quando cada um de $a,b,c$ é menor que 50 e a soma é 100, essas margens podem ser todas positivas, produzindo o ciclo $A\succ_M B\succ_M C\succ_M A$.

## Exemplo resolvido

Os eleitores se dividem em três tipos com percentuais 40, 35 e 25, como no perfil cíclico. Para $A$ contra $B$, os apoiadores de $A$ são os tipos 1 e 3, com total de 65 por cento, e os apoiadores de $B$ são o tipo 2, com 35 por cento, então a margem é de 30 pontos. Para $B$ contra $C$, os tipos 2 e 1 apoiam $B$ com 75 por cento contra $C$ com 25 por cento, margem de 50 pontos. Para $C$ contra $A$, os tipos 3 e 2 apoiam $C$ com 60 por cento contra $A$ com 40 por cento, margem de 20 pontos. Assim, $A$ vence $B$ por 30, $B$ vence $C$ por 50 e $C$ vence $A$ por 20: um ciclo de Condorcet.

## Contraexemplo

A regra da maioria não precisa ser transitiva, como demonstra o perfil cíclico. A maioria par a par pode produzir $A\succ_M B$, $B\succ_M C$ e $C\succ_M A$ sem nenhum vencedor de Condorcet. Uma regra de votação diferente, como a pluralidade ou a contagem de Borda, ainda pode selecionar uma alternativa única no mesmo perfil, mostrando que a regra de agregação importa e não pode ser reduzida à maioria par a par sem perda de informação.

### Erro comum

Os estudantes às vezes contam uma comparação par a par como duas disputas ordenadas ou esquecem que eleitores cíclicos podem apoiar um candidato em uma disputa par a par e seu oponente em outra. Conte cada par não ordenado uma única vez e some o apoio de cada lado em todos os tipos de eleitores com cuidado.

## Conceitos relacionados

Esta aula se baseia em Jogos na forma normal e matrizes de pagamento. Ela fornece a base para o teorema da impossibilidade de Arrow.
