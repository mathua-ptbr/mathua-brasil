# Modelos de seguro markovianos multiestado

Muitos contratos de seguro cobrem eventos além da morte, como invalidez, recuperação, aposentadoria ou cuidados de longa duração. Um modelo markoviano multiestado representa o status do segurado como um conjunto finito de estados e atribui probabilidades de transição de um ano entre eles. Os benefícios e prêmios do seguro tornam-se funções das probabilidades de ocupação e dos eventos de transição, que podem ser calculados por multiplicação de matrizes e recursões de estados.

## Probabilidade de transição em dois passos em um modelo multiestado

Considere um modelo com os estados ativo, inválido e morto. Sejam $p_{aa},p_{ad}$ as probabilidades de um ano de ativo para ativo e de ativo para inválido, e sejam $p_{da},p_{dd}$ as probabilidades de inválido para ativo e de inválido para inválido; a morte é absorvente. Se a invalidez for absorvente ao longo de dois anos, a probabilidade em dois passos de ativo para inválido é $p_{aa}p_{ad}+p_{ad}p_{dd}$, representando ou permanecer ativo e depois tornar-se inválido, ou tornar-se inválido e depois permanecer inválido. Com $p_{ad}=0,05$ e $p_{da}=0,20$, $p_{aa}=0,95$ e $p_{dd}=0,80$ (se a morte for ignorada), a probabilidade em dois passos é $0,05(0,95)+0,05(0,80)=0,0875$.

## Duração esperada até sair de um estado

O tempo esperado de permanência em um estado transitório antes de sair segue uma série geométrica. Se a probabilidade de um ano de permanecer inválido é $p_{dd}<1$ e, caso contrário, a vida deixa o estado de invalidez, o número de anos passados como inválido tem média $1/(1-p_{dd})$. Com $p_{dd}=0,80$, a duração esperada é de 5 anos. De modo mais geral, a série geométrica matricial $\sum_{k\ge0}Q^k=(I-Q)^{-1}$ fornece os tempos esperados de ocupação para uma matriz de estados transitórios $Q$; cada entrada conta o número esperado de visitas ou anos passados em um estado partindo de outro.

## Valor presente do benefício de invalidez em modelo multiestado

Um benefício multiestado é avaliado multiplicando-se a probabilidade de transição relevante pelo fator de desconto e pelo valor do benefício. Se um benefício de invalidez $B$ é pago ao final do ano na transição de ativo para inválido, o valor presente esperado para o primeiro ano é $Bv p_{ad}$. Com $B=100.000$, $p_{ad}=0,05$ e $i=0,05$, isso é $100.000(20/21)(0,05)=4.761,90$. Se o benefício for pagável por vários anos ou na entrada em um estado, o cálculo soma as probabilidades descontadas de eventos de transição ou ocupação ao longo das durações, exatamente como em um modelo de decremento único, mas com probabilidades de transição específicas de cada estado.

## Definição e notação

Um modelo markoviano multiestado especifica um conjunto finito de estados e probabilidades de transição de um ano $p_{ij}$ do estado $i$ para o estado $j$, reunidas em uma matriz de transição estocástica por linhas $P$ cujas linhas somam um. As probabilidades de transição em $n$ passos são entradas de $P^n$. Para estados transitórios com submatriz $Q$ satisfazendo raio espectral menor que um, o tempo esperado passado em estados transitórios antes da absorção é $(I-Q)^{-1}$. Um pagamento de benefício acionado por uma transição ou pela ocupação de um estado tem valor presente atuarial igual ao benefício descontado esperado sob o modelo markoviano.

## Hipóteses e escopo

- O processo é markoviano: a distribuição do próximo estado depende apenas do estado atual e não do caminho usado para alcançá-lo.
- As probabilidades de transição são não negativas e cada linha soma um, com estados absorventes tendo probabilidade de autotransição igual a um.
- As transições e os benefícios ocorrem nos instantes discretos declarados, e o desconto usa uma taxa de juros constante, a menos que o modelo especifique o contrário.
- Os tempos esperados de ocupação $(I-Q)^{-1}$ exigem que a submatriz transitória $Q$ tenha raio espectral menor que um, para que a série geométrica convirja.

## Dedução

Pela propriedade de Markov e pela lei da probabilidade total, a probabilidade de transição em dois passos de $i$ para $j$ é $\sum_m p_{im}p_{mj}$, a entrada $(i,j)$ de $P^2$. Para o exemplo de ativo para inválido, apenas os estados intermediários ativo e inválido contribuem, dando $p_{aa}p_{ad}+p_{ad}p_{dd}$. Para o tempo esperado em um estado transitório, o número total esperado de anos no estado $j$ partindo de $i$ satisfaz o sistema linear $N=I+QN$, logo $N=(I-Q)^{-1}$. Um benefício pagável na transição $i\to j$ ao final do primeiro ano tem valor presente esperado $Bvp_{ij}$ condicionado a começar no estado $i$.

## Exemplo resolvido

Tome $p_{ad}=0,05$, $p_{da}=0,20$ e morte absorvente com $p_{aa}=0,95$, $p_{dd}=0,80$ (ignorando a morte direta para isolar o exemplo). A probabilidade em dois passos de ativo para inválido é $0,95(0,05)+0,05(0,80)=0,0475+0,0400=0,0875$. Se uma vida inválida permanece inválida com probabilidade 0,80 a cada ano, o número esperado de anos passados como inválido antes de sair é $1/(1-0,80)=5$. Um benefício de invalidez de um ano de $B=100.000$ pago ao final do ano na transição de ativo para inválido com $i=0,05$ tem valor presente $100.000(20/21)(0,05)=4.761,90$. Se a probabilidade de transição dobrar para 0,10, o valor do benefício dobra para $9.523,81$.

## Contraexemplo

A hipótese de Markov falha se as probabilidades de transição dependerem da duração em um estado ou de estados passados. Por exemplo, se uma pessoa inválida há três anos tem probabilidade de recuperação diferente de uma pessoa recém-inválida, uma matriz $P$ de um ano homogênea no tempo fornece probabilidades plurianuais incorretas. Do mesmo modo, se a mortalidade depender do histórico de tabagismo que não é um estado, duas vidas no mesmo estado ativo podem ter probabilidades diferentes. Outra falha é usar $(I-Q)^{-1}$ quando um estado transitório tem raio espectral um, por exemplo um estado sem probabilidade de saída; então a duração esperada é infinita e a matriz inversa não existe.

## Erro comum

Um erro comum é somar probabilidades de transição entre caminhos de forma incorreta ou usar probabilidades de um passo para eventos plurianuais. A probabilidade de ativo para inválido ao longo de dois anos não é $2p_{ad}$; a expressão correta leva em conta permanecer ativo e depois transicionar e as transições a partir do estado de invalidez, dando 0,0875 em vez de 0,10 no exemplo. Outro erro é pagar um benefício por morte ou invalidez em qualquer caminho sem ponderar pela probabilidade de a vida estar no estado inicial no começo do ano; as probabilidades de ocupação dos estados devem multiplicar as probabilidades de transição nos cálculos plurianuais.

## Conceitos relacionados

Esta aula baseia-se na equação diferencial de Thiele para reservas contínuas e em cadeias de Markov. Ela dá suporte a aplicações posteriores de agregação de risco e capital no domínio.
