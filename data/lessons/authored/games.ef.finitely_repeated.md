# Jogos repetidos finitamente e desenrolar

A repetição finita permite que os jogadores condicionem o jogo atual às ações passadas, mas uma data terminal conhecida cria pressão de indução retroativa. Em jogos repetidos finitamente com um único equilíbrio do jogo-estágio, a cooperação se desenrola do último período até o primeiro. Os pagamentos totais são somas não descontadas dos pagamentos de estágio ao longo do número conhecido de períodos.

## Pagamentos de estágio em um horizonte finito

Se um jogo-estágio é jogado por $T$ períodos e rende pagamento $u$ em todos os períodos, o pagamento total é $Tu$. Por exemplo, $T=8$ e $u=6$ dão 48. Quando os pagamentos variam entre os períodos, o pagamento total é a soma $u_1+u_2+\dots+u_T$ em vez do produto. A repetição com ações passadas observáveis amplia o espaço de estratégias porque a ação de um jogador pode depender do histórico de jogo.

## Desenrolar e indução retroativa

Suponha que um jogo-estágio tenha um único pagamento de equilíbrio de Nash $d$ e que a cooperação mútua pagaria $c>d$. No período final, a cooperação não pode ser sustentada porque é a última chance e a ação de Nash do estágio é dominante ali. Sabendo que o período final rende $d$, o penúltimo período também não tem recompensa futura pela cooperação e, portanto, rende $d$, e a indução desenrola a cooperação ao longo de todos os $T$ períodos. O único pagamento de equilíbrio perfeito em subjogos é $Td$. Por exemplo, com $T=5$ e $d=3$, o pagamento total é 15 mesmo que a cooperação pagasse 5 por período.

## Incentivos de desvio no último período

No período final não há pagamento de continuação para punir ou recompensar o jogo, então um jogador compara o pagamento imediato de desvio $t$ com o pagamento de cooperação $c$. O ganho de um período ao desviar é $t-c$. Por exemplo, se a cooperação paga 4 e o desvio paga 9, o ganho no período final é 5. Em períodos anteriores, esse ganho pode ser compensado por punição futura, mas com uma data de término certa a indução retroativa remove essa compensação período a período.

## Definição

Seja $G$ um jogo-estágio finito jogado nos períodos $t=1,\dots,T$, onde $T$ é finito e conhecido. Uma estratégia de jogo repetido para o jogador $i$ mapeia todo histórico público de ações passadas para uma ação no jogo-estágio. O pagamento total não descontado é $\sum_{t=1}^T u_i(a^t)$. Um perfil de estratégias é um equilíbrio perfeito em subjogos do jogo repetido se sua restrição a todo histórico for um equilíbrio de Nash do jogo de continuação.

## Dedução

Prove por indução sobre o número de períodos restantes que o equilíbrio de Nash do jogo-estágio é jogado em todos os períodos restantes. Com um período restante, a afirmação é a definição de um equilíbrio do jogo-estágio. Suponha que valha sempre que restarem no máximo $k$ períodos e considere um histórico com $k+1$ períodos restantes. Qualquer que seja a ação que um jogador tome hoje, o jogo em todos os períodos posteriores é determinado pela hipótese de indução e rende o mesmo pagamento de continuação, independentemente da ação de hoje. Logo, a ação ótima de hoje deve maximizar o pagamento do período atual e, portanto, deve ser uma melhor resposta do jogo-estágio. A indução dá o desenrolar até o primeiro período.

## Exemplo resolvido

Um jogo-estágio de dilema dos prisioneiros paga 3 sob cooperação mútua, 5 por desvio unilateral contra um cooperador, 2 sob desvio mútuo e 0 por ser explorado. O único equilíbrio de Nash do estágio é o desvio mútuo com pagamento 2 para cada um. Em um jogo repetido $T=7$ vezes, a indução retroativa diz que ambos desviam em todos os períodos, então o pagamento total é $7\cdot2=14$ para cada um. Apenas no último período, desviar da cooperação ganharia $5-3=2$ imediatamente, sem perda futura.

## Contraexemplo

A repetição finita nem sempre força o desenrolar quando o jogo-estágio tem múltiplos equilíbrios de Nash ou quando os jogadores têm monitoramento imperfeito e informação privada. Por exemplo, em um jogo-estágio com dois equilíbrios, um equilíbrio pode usar um como recompensa e outro como punição, de modo que crenças dependentes do histórico podem sustentar resultados diferentes mesmo que o horizonte seja finito. O argumento do desenrolar exige que o valor de continuação do estágio seja determinado de forma única no final.

### Erro comum

Os estudantes às vezes pensam que uma longa repetição finita se comporta como uma infinita, ou esquecem que o último período não tem punição futura. A indução retroativa começa no período terminal conhecido e trabalha de trás para frente, então a condição terminal determina se a cooperação sobrevive.

## Conceitos relacionados

Esta aula se baseia no equilíbrio de Nash perfeito em subjogos. Ela fornece a base para Jogos repetidos infinitamente e pagamentos descontados e Construção de reputação sob informação incompleta.
