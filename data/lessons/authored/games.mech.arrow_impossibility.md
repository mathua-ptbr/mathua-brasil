# Teorema da impossibilidade de Arrow

O teorema da impossibilidade de Arrow afirma que nenhuma função de bem-estar social pode satisfazer simultaneamente domínio irrestrito, não ditadura, eficiência de Pareto e independência de alternativas irrelevantes quando há pelo menos três alternativas. O teorema revela uma tensão fundamental entre respeitar as preferências individuais e produzir uma ordenação coletiva consistente. Seus axiomas são a referência para avaliar mecanismos de escolha social.

## Independência de alternativas irrelevantes

A independência de alternativas irrelevantes (IIA) exige que a ordenação social de duas alternativas $x$ e $y$ dependa apenas de como os eleitores ordenam $x$ em relação a $y$, e não de suas ordenações das demais alternativas. Com $m$ alternativas, o número de pares ordenados de alternativas distintas é
$$m(m-1),$$
e com $m=5$ há 20 comparações ordenadas. A ordenação social relativa de cada par deve ser determinada separadamente. Esse axioma bloqueia regras baseadas em pontuação, como a contagem de Borda, porque uma terceira alternativa pode alterar a margem entre outras duas.

## Ordenações e restrições posicionais

Uma ordenação estrita de $m$ alternativas é uma permutação das alternativas, portanto há $m!$ ordenações estritas. Se uma alternativa designada for fixada na posição $r$ contada a partir do topo, as $m-1$ alternativas restantes podem ser arranjadas arbitrariamente, o que dá
$$(m-1)!$$
ordenações para aquela posição. Por exemplo, com $m=4$ alternativas há $4!=24$ ordenações no total, e para qualquer posição fixa $r$ há $3!=6$ ordenações que colocam uma alternativa escolhida ali. Essa contagem é útil para avaliar o tamanho dos perfis de preferência e o número de entradas de uma função de bem-estar social.

## Ditaduras e domínio irrestrito

Uma função de bem-estar social ditatorial sempre ordena as alternativas de acordo com a ordenação de um eleitor designado, independentemente dos demais eleitores. Com $n$ eleitores e pelo menos três alternativas, escolher um eleitor como ditador dá $n$ funções de bem-estar social ditatoriais, uma para cada possível ditador. O teorema de Arrow diz que, se uma função de bem-estar social com pelo menos três alternativas satisfaz domínio irrestrito, unanimidade de Pareto e IIA, então ela deve ser uma dessas $n$ ditaduras. Por exemplo, com $n=9$ eleitores há 9 funções de bem-estar social ditatoriais.

## Definição

Seja $X$ um conjunto finito de pelo menos três alternativas e $N$ um conjunto finito de eleitores. Uma função de bem-estar social $F$ associa cada perfil de ordenações estritas dos eleitores a uma ordenação social de $X$. $F$ satisfaz domínio irrestrito se estiver definida para todo perfil, eficiência de Pareto se todos os eleitores ordenando $x$ acima de $y$ implicar que a sociedade ordena $x$ acima de $y$, IIA se a ordenação social de qualquer par $\{x,y\}$ depender apenas das ordenações dos eleitores restritas a $\{x,y\}$ e ditadura se existir um eleitor $d$ tal que $F$ sempre concorde com a ordenação de $d$. O teorema de Arrow afirma que nenhum $F$ satisfaz os quatro axiomas quando $|X|\ge3$ e $|N|\ge2$.

## Dedução

A prova padrão procede em dois lemas. Primeiro, existe um eleitor pivô para um par de alternativas: variar os eleitores um a um de ordenar unanimemente $x$ acima de $y$ para ordenar unanimemente $y$ acima de $x$ deve produzir uma mudança social em algum eleitor, e a IIA permite identificar essa mudança com um eleitor decisivo naquele par. Segundo, a decisividade em um par se estende a todos os pares e a todos os perfis usando Pareto e IIA, mostrando que o eleitor pivô é um ditador. Portanto, as únicas funções de bem-estar social que satisfazem domínio irrestrito, Pareto e IIA são ditaduras, e há exatamente $n$ delas. A contagem de pares e ordenações é combinatória à parte: $m(m-1)$ pares ordenados e $m!$ ordenações estritas, com $(m-1)!$ ordenações para cada posição fixa de uma alternativa designada.

## Exemplo resolvido

Uma eleição tem $m=4$ alternativas e $n=7$ eleitores. Há $4!=24$ ordenações estritas possíveis das alternativas e $4(3)=12$ pares ordenados de alternativas distintas. Colocar uma alternativa fixa na posição 2 deixa $3!=6$ ordenações das alternativas restantes. O teorema de Arrow diz que, se a regra satisfaz domínio irrestrito, Pareto e IIA, a sociedade deve seguir um dos 7 eleitores como ditador. Assim, entre as 7 regras ditatoriais, não há regra não ditatorial que mantenha os três axiomas.

## Contraexemplo

A regra da maioria aos pares satisfaz Pareto e domínio irrestrito, mas viola a transitividade, não a IIA: o ciclo de Condorcet em três alternativas produz $A\succ B$, $B\succ C$ e $C\succ A$, portanto não é uma função de bem-estar social que produz uma ordenação transitiva. A contagem de Borda produz uma ordenação transitiva e satisfaz Pareto, mas viola a IIA porque acrescentar uma terceira alternativa pode alterar a ordenação social relativa das duas originais. Essas falhas ilustram por que as condições de Arrow não podem coexistir todas.

### Erro comum

Os estudantes às vezes afirmam que o teorema de Arrow diz que nenhuma escolha social é possível, ou esquecem que domínio irrestrito e pelo menos três alternativas são hipóteses essenciais. O teorema descarta funções de bem-estar social não ditatoriais que satisfaçam todos os axiomas em domínios irrestritos com três ou mais alternativas.

## Conceitos relacionados

Esta aula se baseia em Regras de escolha social e Paradoxo de Condorcet. Ela fornece a base para Estratégia à prova de manipulação e Gibbard-Satterthwaite.
