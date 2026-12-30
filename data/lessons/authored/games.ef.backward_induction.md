# Indução retroativa em jogos de informação perfeita

A indução retroativa resolve jogos finitos de informação perfeita começando pelos últimos nós de decisão e substituindo cada um pelo pagamento da melhor continuação de quem decide. Repetir esse retrocesso em direção à raiz produz um equilíbrio perfeito em subjogos e um pagamento de equilíbrio único em jogos genéricos. O método captura a racionalidade sequencial porque cada decisão é ótima dado o jogo de continuação que de fato se segue.

## Indução retroativa em nós de decisão terminais

Em um nó de decisão final, quem decide não tem escolhas futuras a antecipar e simplesmente seleciona o maior pagamento de continuação disponível. Se os dois pagamentos terminais no nó são $u$ e $v$, a indução retroativa substitui o nó por $\max(u,v)$. Por exemplo, se quem decide por último pode terminar com 30 ou 47, o valor do nó é 47. Esse passo de substituição é o caso base do algoritmo de retrocesso.

## Retrocesso ao longo dos estágios

Retroceder um jogo de dois estágios exige avaliar cada subjogo de baixo para cima. Suponha que o jogador 1 pode parar com pagamento $u_1$ ou avançar para um nó em que o jogador 2 escolhe entre os pagamentos $u_2$ e $u_3$ para o jogador 1, enquanto o jogador 2 minimiza o pagamento do jogador 1. O jogador 2 escolhe $\min(u_2,u_3)$ nesse nó, e o jogador 1 então escolhe
$$\max\bigl(u_1,\min(u_2,u_3)\bigr).$$
Para $u_1=5$, $u_2=8$, $u_3=3$ o valor de continuação é 3 e o jogador 1 escolhe 5. A ordem das operações importa: avalie primeiro o nó posterior.

## Jogos de retirada e posições vencedoras

A indução retroativa também resolve jogos combinatórios. Em um jogo de retirada em que os jogadores alternadamente removem 1 ou 2 fichas e o jogador que retira a última ficha vence, uma pilha de 0 fichas é perdedora para quem deve jogar, porque o oponente acabou de retirar a última ficha. Trabalhando de baixo para cima, mostra-se que os múltiplos de 3 são posições perdedoras: a partir de um múltiplo de 3, qualquer retirada deixa um não múltiplo, enquanto a partir de qualquer não múltiplo quem joga pode remover o resto módulo 3 para deixar um múltiplo de 3. Para $n=14$ o primeiro jogador remove 2 fichas para deixar 12.

## Definição

Um jogo finito em forma extensiva com informação perfeita tem uma árvore na qual todo conjunto de informação é unitário e todas as histórias terminais são finitas. A indução retroativa atribui a cada nó terminal seu vetor de pagamentos e então trabalha dos nós de decisão mais profundos para cima: em um nó controlado pelo jogador $i$, mantém a continuação cujo pagamento ao jogador $i$ é máximo. Os valores atribuídos na raiz são os pagamentos da indução retroativa, e as ações selecionadas formam um equilíbrio perfeito em subjogos.

## Dedução

Prove por indução sobre a altura de um nó que a indução retroativa produz um equilíbrio perfeito em subjogos na subárvore enraizada ali. Em um nó terminal o conjunto de ações é vazio e a afirmação é imediata. Em um nó de decisão de altura $h>0$, pela hipótese de indução cada subárvore filha tem uma continuação perfeita em subjogos. A melhor resposta do jogador $i$ no nó deve escolher um filho cujo pagamento de continuação seja máximo; caso contrário, um desvio unilateral para um filho melhor aumentaria o pagamento. Selecionar tal filho e combiná-lo com as continuações indutivas produz a perfeição em subjogos para toda a subárvore, e o caso da raiz conclui a prova.

## Exemplo resolvido

Em uma árvore de entrada em mercado, o jogador 1 escolhe Fora, com pagamento 4, ou Entrar. Após Entrar, o jogador 2 escolhe Lutar ou Acomodar. Lutar dá ao jogador 1 pagamento 0 e ao jogador 2 pagamento $-2$, enquanto Acomodar dá ao jogador 1 pagamento 6 e ao jogador 2 pagamento 3. Trabalhando de trás para frente, o jogador 2 prefere Acomodar porque $3>-2$. Assim, Entrar leva ao pagamento 6 para o jogador 1, e na raiz o jogador 1 compara o 4 de Fora com 6 e escolhe Entrar. O resultado perfeito em subjogos é $(6,3)$.

## Contraexemplo

Uma ameaça não crível pode mudar o conjunto de equilíbrios de Nash da forma normal, mas não o resultado da indução retroativa. Suponha que o jogador 2 anuncie que, após Entrar, jogará Lutar, embora Acomodar dê 3 em vez de $-2$. O perfil (Fora, Lutar) pode ser um equilíbrio de Nash da forma estratégica se a ameaça de lutar do jogador 2 dissuadir a entrada, mas não é perfeito em subjogos porque, no nó do jogador 2, Lutar é estritamente pior do que Acomodar. A indução retroativa rejeita a ameaça.

### Erro comum

Um erro comum é avaliar uma decisão da raiz antes de avaliar o nó mais profundo que a segue, ou supor que um jogador escolhe uma ação que só é ótima condicionada a uma continuação não crível. Comece sempre pelos nós terminais e avance em direção à raiz uma decisão de cada vez.

## Conceitos relacionados

Esta aula se baseia em Jogos em forma extensiva e conjuntos de informação. Ela fornece a base para o Equilíbrio de Nash perfeito em subjogos.
