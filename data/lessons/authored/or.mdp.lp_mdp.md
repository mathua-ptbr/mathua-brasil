# Formulação em programação linear de MDPs com desconto

Processos de decisão de Markov com desconto podem ser resolvidos como programas lineares sobre variáveis de valor. A equação de otimalidade de Bellman é não linear por causa do máximo sobre as ações, mas é equivalente a um programa linear que minimiza a soma dos valores dos estados sujeito a uma desigualdade linear por par estado-ação. O programa linear dual usa medidas de ocupação com desconto e tem interpretação econômica como a maximização da recompensa esperada com desconto sobre fluxos de ocupação estacionários.

## Definição e notação

Para um MDP com desconto com $n = |S|$ estados, conjuntos de ações $A(s)$, probabilidades de transição $P(s' \mid s,a)$, recompensas $r(s,a)$ e fator de desconto $0 \le \beta < 1$, o PL primal tem uma variável $V(s)$ por estado e uma restrição por par estado-ação $(s,a)$:
$$\min \sum_{s \in S} V(s) \quad \text{sujeito a} \quad V(s) - \beta \sum_{s' \in S} P(s' \mid s,a) V(s') \ge r(s,a) \quad \forall s \in S,\; a \in A(s).$$
O número de restrições é $\sum_s |A(s)|$, igual a $n m$ quando todo estado tem $m$ ações, e o número de variáveis de decisão é $n$. Se o número total de pares estado-ação é $M = \sum_s |A(s)|$, o primal tem $n$ variáveis e $M$ restrições de desigualdade, mais variáveis não negativas ou livres, dependendo das convenções de sinal.

A folga da restrição de Bellman para o estado $s$ e a ação $a$ em um valor candidato $V$ é
$$V(s) - r(s,a) - \beta \sum_{s'} P(s' \mid s,a) V(s').$$
Para uma política com recompensa constante $r$ e desconto $\beta$ para sempre, a recompensa total com desconto no dual é $r/(1-\beta)$.

## Hipóteses e dedução

A formulação em PL supõe estados e ações finitos, recompensas limitadas e $0 \le \beta < 1$. Ela exige que a região viável seja não vazia e limitada inferiormente; com $\beta < 1$, a função valor ótima $V^*$ é finita e viável, e a minimização impede que os valores sejam empurrados para baixo arbitrariamente, pois as restrições exigem que $V(s)$ supere as recompensas mais os valores futuros descontados.

Por que a minimização da soma dos $V(s)$ produz $V^*$? A equação de otimalidade de Bellman exige $V(s) \ge r(s,a) + \beta \sum P V$ para toda ação em todo estado, de modo que qualquer $V$ viável satisfaz $V \ge T V$. A monotonicidade de $T$ implica $V \ge V^*$ componente a componente: partindo de um $V$ viável, a aplicação repetida de $T$ contrai em direção a $V^*$ enquanto permanece abaixo de $V$ por monotonicidade. Assim, toda solução viável é uma cota superior para $V^*$, e o próprio $V^*$ é viável porque satisfaz a igualdade nas ações maximizadoras e a desigualdade em todas as outras. Minimizar a soma das componentes, portanto, seleciona o vetor viável componente a componente menor, que é $V^*$. Uma vez encontrado $V^*$, qualquer ação que atinja a igualdade fornece uma política ótima.

O PL dual usa medidas de ocupação $y(s,a) \ge 0$ e maximiza $\sum_{s,a} y(s,a) r(s,a)$ sujeito ao balanço de fluxo $\sum_a y(s',a) - \beta \sum_{s,a} P(s' \mid s,a) y(s,a) \le$ ponderação do estado inicial, com normalização sobre a ocupação total com desconto. Para um único estado repetido com recompensa constante $r$ e desconto $\beta$, a ocupação total com desconto soma $\sum_{t=0}^\infty \beta^t = 1/(1-\beta)$, de modo que o objetivo dual é $r/(1-\beta)$. O fator de desconto garante que essa soma geométrica seja finita.

## Algoritmo e exemplo resolvido

Construa uma variável por estado e uma desigualdade por par estado-ação. Resolva o PL com um solver padrão de simplex ou de pontos interiores. Extraia $V^*$ e escolha, para cada estado, uma ação cuja restrição esteja ativa (ou cujo valor Q seja máximo). Verifique a otimalidade confirmando que nenhuma restrição de Bellman tem folga negativa $V(s) - r - \beta V'>0$ em uma ação que exceda o valor maximizador; no ótimo, todas as folgas são não negativas e ao menos uma por estado é zero.

Exemplo resolvido. Um MDP com desconto tem $n = 5$ estados e $m = 3$ ações por estado. O PL primal de Bellman tem uma restrição para cada par estado-ação, então o número de restrições é
$$5 \times 3 = 15.$$
O primal tem 5 variáveis de valor antes de qualquer separação em variáveis livres.

Para um cálculo de folga, suponha que uma função valor candidata atribua $V(s) = 100$ ao estado $s$. Para uma ação com recompensa imediata $r = 10$ e valor do próximo estado $V(s') = 60$ sob fator de desconto $\beta = 0.5$, o lado direito de Bellman é
$$10 + 0.5 \times 60 = 40,$$
de modo que a folga da restrição é $V(s) - 40 = 100 - 40 = 60,00$. Uma folga não negativa satisfaz a desigualdade; a política ótima usa uma ação com folga zero em cada estado.

Para uma política de recompensa constante com $r = 80$ a cada período para sempre e $\beta = 0.5$, a recompensa total com desconto no dual é
$$\frac{80}{1 - 0.5} = 160,00.$$

## Contraexemplo

A direção de minimização é essencial. Se, em vez disso, maximizássemos $\sum_s V(s)$ sujeito a $V(s) \ge r+\beta P V$, o objetivo seria ilimitado superiormente, pois somar qualquer constante positiva $C$ a todos os valores preserva as desigualdades quando $\beta < 1$: $V(s)+C - \beta \sum P (V(s')+C) = V(s) - \beta \sum P V(s') + (1-\beta)C$. Com $\beta < 1$, a folga aumenta conforme $C$ cresce, de modo que não existe máximo finito. A minimização escolhe a menor supersolução viável, que é o valor ótimo.

Um segundo contraexemplo é fixar $\beta = 1$ na formulação em PL sem restrições adicionais ou normalização de recompensa média. Então, somar uma constante a todos os valores deixa todas as restrições inalteradas porque $1-\beta = 0$, o objetivo primal é indiferente a deslocamentos e o problema é ilimitado ou degenerado. O desconto $\beta < 1$ é o que torna o PL de Bellman bem posto.

## Erros comuns

Os estudantes frequentemente maximizam o objetivo primal ou esquecem que as soluções viáveis são cotas superiores de $V^*$. O PL primal é uma minimização sobre supersoluções, não uma maximização. Outro erro é escrever a desigualdade com o sinal trocado, como $V(s) \le r + \beta P V$, o que forçaria $V$ abaixo de $V^*$ e tornaria o problema inviável para recompensas positivas.

Um erro frequente é omitir o fator de desconto $\beta$ dos termos de transição ou multiplicar a recompensa por $\beta$ sob uma convenção de início de período inconsistente com a definição do valor. Os estudantes também esquecem que o número de restrições é o número de pares estado-ação, não apenas o número de estados; as restrições para ações subótimas impõem as desigualdades de Bellman, mas podem não estar ativas no ótimo.

## Conceitos relacionados

O programa linear de MDP com desconto conecta a otimalidade de Bellman à dualidade da programação linear e às medidas de ocupação. Ele compartilha a equivalência valor-política da iteração de valor e da iteração de política, e sua estrutura dual se liga ao método simplex e a formulações de MDP com recompensa média e multiobjetivo.
