# Equilíbrio de Nash perfeito em subjogos

A perfeição em subjogos fortalece o equilíbrio de Nash ao exigir otimalidade após cada história possível, e não apenas no caminho de equilíbrio. Em jogos finitos de informação perfeita, ela coincide com a indução retroativa, enquanto em jogos com informação imperfeita restringe o comportamento em cada subjogo próprio. O refinamento elimina equilíbrios sustentados por ameaças não críveis.

## Subjogos e subjogos próprios

Um subjogo com raiz em um nó consiste nesse nó juntamente com todos os seus sucessores, desde que o nó seja um conjunto de informação unitário, de modo que nenhum conjunto de informação seja cortado. Todo nó de decisão, exceto a raiz, é raiz de um subjogo próprio em uma árvore de informação perfeita. Em uma árvore $b$-ária completa de profundidade $d$, o número de nós de decisão é $(b^d-1)/(b-1)$, logo o número de subjogos próprios é
$$\frac{b^d-1}{b-1}-1.$$
Para $b=2$ e $d=3$, há 7 nós de decisão e 6 subjogos próprios.

## Equilíbrio perfeito em subjogos via indução retroativa

Um perfil de estratégias é um equilíbrio de Nash perfeito em subjogos se sua restrição a cada subjogo for um equilíbrio de Nash desse subjogo. Em um jogo finito de informação perfeita, a indução retroativa produz exatamente esse perfil. Em uma raiz com dois ramos, cada um controlado por um minimizador, o valor é
$$\max\bigl(\min(a,b),\min(c,d)\bigr),$$
onde $a,b$ são os pagamentos no primeiro ramo e $c,d$ no segundo. Para $a=9$, $b=4$, $c=7$, $d=8$, os valores dos ramos são 4 e 7, então o jogador que escolhe na raiz seleciona o segundo ramo e recebe 7.

## Jogos de entrada e racionalidade fora do caminho

Em um jogo de entrada, a credibilidade depende dos pagamentos no nó pós-entrada. Suponha que a incumbente ganhe $f$ ao lutar e $a$ ao acomodar, e que a entrante ganhe $o$ ao ficar de fora, $e$ ao entrar quando acomodada e um pagamento negativo quando combatida. Se $f\ge a$, a incumbente luta de forma crível, então a entrante fica de fora e ganha $o$. Se $f<a$, a incumbente acomoda, então a entrante entra e ganha $e$ (supondo $e>o$). Por exemplo, com $f=6$, $a=9$, $o=2$, $e=5$, a incumbente acomoda e o pagamento da entrante no equilíbrio perfeito em subjogos é 5.

## Definição

Seja $G$ um jogo na forma extensiva com memória perfeita. Um subjogo é um subconjunto da árvore do jogo que começa em um único nó de decisão, contém todos os descendentes desse nó e não rompe nenhum conjunto de informação. Um perfil de estratégias $\sigma$ é um equilíbrio de Nash perfeito em subjogos (ENPS) se, para todo subjogo $G'$, a restrição de $\sigma$ a $G'$ for um equilíbrio de Nash de $G'$. Equivalentemente, nenhum jogador tem um desvio lucrativo condicionado a qualquer história que inicie um subjogo.

## Dedução

Em um jogo finito de informação perfeita, a indução retroativa constrói um perfil de estratégias escolhendo uma ação ótima em cada nó de decisão, dadas as estratégias de continuação já determinadas abaixo. Verificamos a perfeição em subjogos por indução na profundidade de um subjogo. Os nós de decisão mais profundos são ótimos por construção. Se toda subárvore própria descendente está resolvida de forma perfeita em subjogos, então, no nó atual, a ação prescrita maximiza o pagamento do jogador entre continuações que são, elas próprias, jogo de equilíbrio, de modo que a restrição é um equilíbrio de Nash do subjogo atual. Repetindo até a raiz, mostra-se que todo subjogo está em equilíbrio.

## Exemplo resolvido

Considere uma árvore em que o jogador 1, na raiz, escolhe o ramo Esquerda ou Direita. Em Esquerda, o jogador 2 escolhe entre pagamentos 5 e 3 para o jogador 1, então a escolha do jogador 2 resulta em 3 para o jogador 1. Em Direita, o jogador 2 escolhe entre pagamentos 7 e 2, resultando em 2 para o jogador 1. Os subjogos próprios são os dois nós do jogador 2; nenhum é omitido. A indução retroativa fornece valores de ramo 3 e 2, então o jogador 1 escolhe Esquerda e recebe 3. O perfil perfeito em subjogos também especifica a ação ótima do jogador 2 no nó Direita, que não é alcançado.

## Contraexemplo

No jogo de entrada com pagamento da entrante $o=2$ ao ficar de fora, $e=5$ ao entrar se acomodada e pagamento negativo se combatida, suponha que o pagamento da incumbente ao lutar seja 6 e ao acomodar seja 9. O perfil em que a entrante fica de fora e a incumbente luta após a entrada pode ser um equilíbrio de Nash se a entrante temer a luta, mas não é perfeito em subjogos, pois no nó pós-entrada a incumbente prefere estritamente 9 a 6. A perfeição em subjogos força a continuação de acomodação e, portanto, a entrada.

### Erro comum

Os estudantes frequentemente verificam apenas o caminho de equilíbrio e ignoram decisões em nós não alcançados, ou contam o jogo inteiro como um subjogo próprio. Um subjogo próprio exclui o próprio jogo completo e deve começar em um conjunto de informação unitário; as ações em cada subjogo próprio devem ser ótimas.

## Conceitos relacionados

Esta aula se baseia em Indução retroativa em jogos de informação perfeita e Equilíbrio de Nash em estratégias puras. Ela fornece a base para Compromisso, ameaças críveis e liderança de Stackelberg, Jogos repetidos finitamente e desenrolamento e Equilíbrio bayesiano perfeito e atualização de crenças.
