# MDPs de recompensa média e iteração de valor relativo

Processos de decisão de Markov de recompensa média otimizam a recompensa de longo prazo por período em vez da recompensa total descontada. Quando as recompensas são obtidas repetidamente para sempre, o desconto pode desaparecer no longo prazo e o objetivo relevante é a recompensa média limite. A equação de otimalidade de recompensa média introduz um ganho escalar $g$ e uma função de valor relativo $h$ definida apenas a menos de uma constante aditiva, levando à iteração de valor relativo.

## Definição e notação

Para um MDP com estados $S$, ações $A(s)$, transições $P(s' \mid s,a)$ e recompensas $r(s,a)$, a recompensa média de uma política estacionária $\pi$ partindo do estado $s$ é
$$g^\pi(s) = \lim_{T \to \infty} \frac{1}{T} \mathbb{E}_\pi\left[\sum_{t=0}^{T-1} r(S_t, A_t) \mid S_0 = s\right],$$
quando o limite existe. Para uma cadeia unichain irredutível sob a política $\pi$, o ganho $g^\pi$ é independente do estado inicial e é igual a $\sum_s \pi_s^\pi r(s)$ onde $\pi^\pi$ é a distribuição estacionária da cadeia. Para um ciclo determinístico de período $L$ com recompensas $r_1, \dots, r_L$, a recompensa média é
$$g = \frac{1}{L}\sum_{j=1}^{L} r_j.$$
Para uma distribuição estacionária com probabilidades $p_s$ e recompensas de estado $r_s$, a recompensa média é $g = \sum_s p_s r_s$.

A equação de otimalidade de recompensa média é
$$g + h(s) = \max_{a \in A(s)} \left[ r(s,a) + \sum_{s' \in S} P(s' \mid s,a) h(s') \right],$$
onde $g$ é a recompensa média ótima e $h$ é a função de valor relativo. Somar uma constante $C$ a todos os $h(s)$ deixa a equação inalterada porque as probabilidades de transição somam um. A iteração de valor relativo atualiza
$$h_{k+1}(s) = \max_a \left[ r(s,a) + \sum_{s'} P(s' \mid s,a) h_k(s') \right] - \max_a \left[ r(s_0,a) + \sum_{s'} P(s' \mid s_0,a) h_k(s') \right]$$
usando um estado de referência $s_0$ para remover a deriva aditiva, e as estimativas de ganho convergem para $g$. A amplitude $\max_s h(s) - \min_s h(s)$ é uma medida de parada para a convergência.

## Hipóteses e dedução

A formulação de recompensa média assume estados e ações finitos, recompensas limitadas e uma estrutura ergódica ou unichain, de modo que as recompensas médias de longo prazo existam e sejam independentes do estado inicial para cada política estacionária. Para problemas multicadeia, as políticas podem ter ganhos diferentes em diferentes classes recorrentes, exigindo vetores de ganho mais elaborados. As hipóteses de convergência da iteração de valor relativo frequentemente incluem aperiodicidade ou o uso de contração de amplitude aprimorada; a iteração de valor relativo pura pode não convergir sem essas condições.

O ganho escalar $g$ pode ser deduzido do comportamento assintótico dos valores descontados quando $\beta \to 1$. Para uma política com distribuição estacionária $\pi$, o valor descontado satisfaz $(1-\beta)V_\beta(s) \to g$ quando $\beta \to 1$ sob ergodicidade unichain, e o desvio O(1) em relação a $g/(1-\beta)$ é o valor relativo (viés) $h(s)$, que mede a vantagem transitória de começar no estado $s$. Na equação de Bellman, mover $g$ para a direita fornece a equação de valor relativo.

Para um ciclo, a fração de tempo de longo prazo gasta em cada estado é $1/L$, então a média das recompensas ao longo do ciclo fornece $g$. Para uma cadeia estacionária geral, o teorema ergódico diz que a distribuição empírica dos estados converge para a distribuição estacionária $\pi$, então a recompensa média por período no tempo converge para $\sum_s \pi_s r_s$. Para uma cadeia de dois estados que passa uma fração $p$ no estado 1, a fórmula ponderada $p r_1 + (1-p) r_2$ é direta. A iteração de valor relativo remove o ganho a cada iteração, de modo que as iteradas permanecem limitadas; sem a subtração, os valores derivam para cima em cerca de $g$ por período. A amplitude de $h$ mede as diferenças restantes entre os estados e contrai sob aperiodicidade adequada.

## Algoritmo e exemplo resolvido

Defina um valor relativo inicial $h_0$, por exemplo, todos zeros. Calcule a atualização de Bellman $T h_k$. Estime o ganho $g_k = (T h_k)(s_0) - h_k(s_0)$ em um estado de referência, defina $h_{k+1}(s) = (T h_k)(s) - (T h_k)(s_0)$ para manter $h_{k+1}(s_0) = 0$ e monitore a amplitude $\max h_k - \min h_k$ até que a amplitude e as estimativas de ganho estejam estáveis. Em seguida, extraia as ações gulosas a partir de $h$ e $g$.

Exemplo resolvido. Uma política determinística percorre ciclicamente três estados com recompensas $r_1 = 30$, $r_2 = 60$ e $r_3 = 30$. Ao longo de um ciclo, a recompensa total é $30 + 60 + 30 = 120$ em 3 períodos, então a recompensa média de longo prazo é
$$g = \frac{120}{3} = 40,00 \text{ por período}.$$

Suponha que um vetor de valor relativo seja $(h_1, h_2, h_3) = (20, 55, 10)$. Seu máximo é 55 e seu mínimo é 10, então a amplitude usada para avaliar a convergência é
$$\operatorname{span}(h) = 55 - 10 = 45.$$

Para uma cadeia estacionária de dois estados, suponha que o estado 1 tenha probabilidade estacionária $p = 60$ por cento e que as recompensas dos estados sejam $r_1 = 25$ e $r_2 = 10$. Então a recompensa média é
$$g = 0,60 \times 25 + 0,40 \times 10 = 15 + 4 = 19,00 \text{ por período}.$$

## Contraexemplo

Em um MDP multicadeia, diferentes classes recorrentes fechadas podem ter recompensas médias diferentes dependendo do estado inicial. Uma política determinística estacionária que entra em uma classe recorrente de baixa recompensa a partir de um estado inicial e em uma classe de alta recompensa a partir de outro tem um vetor de ganho dependente do estado, e não um único escalar $g$. A equação de otimalidade escalar $g+h(s)=\max[r+Ph]$ pode não ter solução com um único $g$ e uma única função de viés em todos os estados. São necessários algoritmos de otimalidade com viés ou algoritmos gerais para multicadeia.

Um segundo contraexemplo é supor que políticas ótimas de recompensa média maximizam a recompensa descontada para todo $\beta$ próximo de um. Em problemas multicadeia ou periódicos, as políticas ótimas de Blackwell podem não coincidir com todas as políticas ótimas de recompensa média, e tomar $\beta \to 1$ pode favorecer políticas com melhor viés transitório mesmo quando o ganho médio empata. Reciprocamente, uma política ótima de recompensa média pode ser subótima para um horizonte finito ou para um desconto significativo, porque os transientes importam.

## Erros comuns

Os estudantes frequentemente calculam a recompensa média dividindo a recompensa total pelo número de estados distintos quando a política não é um ciclo simples não ponderado ou quando as transições tornam alguns estados mais frequentes. Use probabilidades estacionárias ou ponderação pelo período do ciclo. Outro erro é esquecer de subtrair o ganho ou o valor do estado de referência na iteração de valor relativo, de modo que o vetor de valores cresce sem limite e a amplitude se torna sem sentido.

Um erro conceitual frequente trata a função de valor relativo $h$ como única. Ela é definida apenas a menos de uma constante aditiva, e uma normalização como $h(s_0)=0$ é uma convenção, não uma propriedade. Os estudantes também confundem recompensa média por época de decisão com recompensa por unidade de tempo quando os tempos de permanência diferem por estado; formulações semi-Markov exigem ponderação pelo tempo.

## Conceitos relacionados

Os MDPs de recompensa média se conectam aos MDPs descontados por meio do limite $\beta \to 1$ e à iteração de política por meio de passos de melhoria de ganho-viés. Eles dependem das distribuições estacionárias de cadeias de Markov e da iteração de valor relativo, e modelam a vazão de longo prazo, as taxas de custo e o desempenho de sistemas de atendimento.
