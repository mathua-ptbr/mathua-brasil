# Processos de decisão de Markov com desconto e horizonte infinito

Processos de decisão de Markov com desconto e horizonte infinito modelam decisões sequenciais ao longo de um horizonte ilimitado, ponderando recompensas futuras por um fator de desconto $\beta \in [0,1)$. O desconto mantém os valores finitos, torna o operador de otimalidade de Bellman uma contração e garante a existência de uma política ótima determinística estacionária. A função de valor é o único ponto fixo da equação de otimalidade de Bellman.

## Definição e notação

Um MDP com desconto consiste em um conjunto finito de estados $S$, um conjunto finito de ações $A(s)$ para cada estado, probabilidades de transição $P(s' \mid s, a)$ e recompensas $r(s,a)$ limitadas em valor absoluto. O fator de desconto satisfaz $0 \le \beta < 1$. Para uma política determinística estacionária $\pi: S \to A$, a função de valor é
$$V^\pi(s) = \mathbb{E}_\pi\left[\sum_{t=0}^{\infty} \beta^t r(S_t, A_t) \mid S_0 = s\right].$$
A equação de otimalidade de Bellman para o valor ótimo $V^*$ é
$$V^*(s) = \max_{a \in A(s)} \left[ r(s,a) + \beta \sum_{s' \in S} P(s' \mid s, a) V^*(s') \right].$$
O operador de otimalidade de Bellman $T$ leva uma função de valor $V$ a $(TV)(s) = \max_a [r(s,a) + \beta \sum_{s'} P(s' \mid s,a)V(s')]$.

## Hipóteses e dedução

O modelo assume estados e ações finitos, probabilidades de transição e recompensas homogêneas no tempo, recompensas limitadas, transições de Markov e fator de desconto estritamente menor que um. Assume que o tomador de decisão maximiza a recompensa esperada descontada e pode observar o estado atual. O desconto pode ser interpretado como uma probabilidade de sobrevivência $\beta$ a cada período ou como uma preferência por recompensas mais próximas no tempo.

A existência e a unicidade de $V^*$ decorrem do teorema do ponto fixo para contrações na norma do supremo. Para quaisquer duas funções de valor limitadas $U$ e $V$,
$$|(TU)(s) - (TV)(s)| \le \max_a \beta \left|\sum_{s'} P(s' \mid s,a)(U(s')-V(s'))\right| \le \beta \|U - V\|_\infty.$$
Como $0 \le \beta < 1$, $T$ é uma contração com módulo $\beta$, logo possui um único ponto fixo $V^*$. Iterar $T$ converge para $V^*$ a partir de qualquer valor inicial limitado e o ponto fixo satisfaz a equação de otimalidade de Bellman.

Para uma política estacionária fixa $\pi$, o valor satisfaz o sistema linear $V^\pi = r^\pi + \beta P^\pi V^\pi$, cuja solução é $V^\pi = (I - \beta P^\pi)^{-1} r^\pi$, pois o raio espectral de $\beta P^\pi$ é no máximo $\beta < 1$. A teoria padrão de MDPs mostra que existe uma política determinística estacionária que atinge $V^*$; a randomização é desnecessária para a recompensa esperada descontada com estado observado.

Para um ciclo determinístico alternado de dois estados com recompensas $r_1$ e $r_2$, o valor no estado 1 satisfaz
$$V_1 = r_1 + \beta(r_2 + \beta V_1) = \frac{r_1 + \beta r_2}{1-\beta^2}.$$

## Algoritmo e exemplo resolvido

Dois métodos exatos principais resolvem MDPs com desconto: a iteração de valor aplica $T$ repetidamente até que a variação na norma do supremo seja pequena, e a iteração de política alterna a avaliação da política por meio de uma resolução de sistema linear com a melhoria gulosa da política. Para problemas pequenos, resolva a equação não linear de Bellman comparando os valores das políticas ou enumerando as políticas determinísticas. Uma vez conhecido $V^*$, extraia uma ação ótima em cada estado maximizando $r(s,a) + \beta \sum P(s' \mid s,a)V^*(s')$.

Exemplo resolvido. Uma política estacionária alterna entre a recompensa $r_1 = 20$ no estado 1 e a recompensa $r_2 = 10$ no estado 2, retornando ao estado 1 após o estado 2. Com fator de desconto $\beta = 0,5$, o valor do estado 1 é
$$V_1 = \frac{20 + 0,5 \times 10}{1 - 0,5^2} = \frac{20 + 5}{0,75} = \frac{25}{0,75} \approx 33,33.$$

Para uma atualização de Bellman, a ação A dá recompensa 10 e transita para o valor 20; a ação B dá recompensa 8 e transita para o valor 30; o fator de desconto é $\beta = 0,5$. Então
$$Q_A = 10 + 0,5 \times 20 = 20,00, \qquad Q_B = 8 + 0,5 \times 30 = 23,00.$$
O valor ótimo da atualização é $\max(20, 23) = 23,00$ e a ação B é selecionada.

Para um fluxo de caixa descontado de $r = 1000$ recebido em $T = 2$ períodos com taxa de desconto de 10 por cento por período, $\beta = (100-10)/100 = 0,90$ e o valor presente é
$$1000 \times 0,90^2 = 1000 \times 0,81 = 810,00.$$

## Contraexemplo

Se $\beta = 1$ e as recompensas são positivas para sempre, a soma infinita $\sum_{t=0}^{\infty} r$ diverge. O operador de Bellman com $\beta = 1$ não é uma contração, pontos fixos podem não existir em funções limitadas e a estrutura de MDP com desconto falha. Tais problemas exigem formulações de recompensa média ou recompensa total com noções de otimalidade diferentes.

Outro contraexemplo é escolher ações maximizando apenas a recompensa imediata $r(s,a)$. Uma regra gulosa de um passo ignora o valor descontado futuro e pode ficar presa em um estado armadilha de baixa recompensa. O operador de Bellman compara $r(s,a) + \beta \mathbb{E}[V(s')]$, não apenas $r(s,a)$.

## Erros comuns

Os estudantes frequentemente tratam o fator de desconto como a taxa de juros em vez do multiplicador de desconto de um período. Se a taxa de juros ou de desconto é $b$ por cento, o multiplicador é $\beta = 1 - b/100 = (100-b)/100$, um número entre zero e um, e não $b$ em si.

Outro erro aplica o desconto após a primeira recompensa de forma incorreta ou escreve $V = \beta r + \beta V'$ para uma recompensa recebida no início do período. A convenção de tempo deve ser consistente e resolver $V = r + \beta V'$ resulta em $V = r/(1-\beta)$ para recompensa constante. Os estudantes também supõem que a política ótima deve ser randomizada ou dependente do tempo; para MDPs com desconto, sempre existe uma política ótima determinística estacionária.

## Conceitos relacionados

MDPs com desconto estendem a programação dinâmica de horizonte finito e sustentam a iteração de valor, a iteração de política e as formulações de programação linear. Eles se conectam a aplicações contrativas e sistemas lineares, e seus métodos de solução reaparecem no aprendizado por reforço e na programação dinâmica aproximada.
