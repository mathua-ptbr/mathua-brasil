# Avaliação de política e iteração de política de Howard

A iteração de política resolve processos de decisão de Markov descontados alternando duas etapas: avaliar o valor exato da política estacionária atual resolvendo um sistema linear e, em seguida, melhorar a política de forma gulosa em relação a esse valor. Como existem apenas finitamente muitas políticas estacionárias determinísticas, a iteração de política de Howard termina em um número finito de melhorias e retorna uma política ótima.

## Definição e notação

Para um MDP descontado com conjunto de estados $S$, conjunto de ações $A(s)$, probabilidades de transição $P(s' \mid s,a)$, recompensas $r(s,a)$ e fator de desconto $0 \le \beta < 1$, uma política determinística estacionária $\pi$ escolhe uma ação $\pi(s) \in A(s)$ por estado. A avaliação de política para $\pi$ calcula a solução única $V^\pi$ do sistema linear
$$V^\pi(s) = r(s,\pi(s)) + \beta \sum_{s' \in S} P(s' \mid s, \pi(s)) V^\pi(s'), \qquad s \in S,$$
ou, na forma matricial, $V^\pi = (I - \beta P_\pi)^{-1} r_\pi$. Dado $V^\pi$, definem-se os valores de ação
$$Q^\pi(s,a) = r(s,a) + \beta \sum_{s'} P(s' \mid s,a) V^\pi(s').$$
A melhoria de política define $\pi'(s) \in \arg\max_{a \in A(s)} Q^\pi(s,a)$ para cada estado. Se nenhuma ação proporciona uma melhoria estrita em relação a $\pi(s)$, então $V^\pi = V^*$ e $\pi$ é ótima. A vantagem da ação $a$ sobre a ação da política atual é $A^\pi(s,a) = Q^\pi(s,a) - V^\pi(s) \ge 0$ para a comparação do candidato melhorado.

O número de políticas estacionárias determinísticas é $|A|^{|S|}$ quando todo estado tem o mesmo número de ações $|A|$; esse é um limite superior para o número de avaliações de política antes da terminação.

## Hipóteses e dedução

O método pressupõe estados e ações finitos, recompensas limitadas, $0 \le \beta < 1$, modelo de transição conhecido e capacidade de resolver sistemas lineares exatamente. Pressupõe que políticas determinísticas estacionárias são suficientes, o que vale para MDPs descontados. Não exige que as transições sejam acíclicas; ciclos e auto-laços são tratados pela inversa matricial $(I-\beta P_\pi)^{-1}$.

A invertibilidade de $I - \beta P_\pi$ decorre de $P_\pi$ ser uma matriz estocástica com raio espectral um, de modo que $\beta P_\pi$ tem raio espectral no máximo $\beta < 1$. A série de Neumann $\sum_{k=0}^{\infty} \beta^k P_\pi^k = (I-\beta P_\pi)^{-1}$ converge e é igual ao núcleo de ocupação descontada esperada, de modo que a solução $V^\pi$ é a recompensa descontada esperada a partir de cada estado.

Para a melhoria de política, suponha que $\pi'$ escolhe ações satisfazendo $Q^\pi(s,\pi'(s)) \ge V^\pi(s) = Q^\pi(s,\pi(s))$ para todos os estados, com desigualdade estrita em pelo menos um estado. Então
$$T_{\pi'} V^\pi \ge V^\pi,$$
onde $T_{\pi'}$ é o operador de backup da política. Como $T_{\pi'}$ é uma $\beta$-contração monótona, iterar fornece $V^{\pi'} \ge V^\pi$, com melhoria estrita em pelo menos um estado quando há vantagem de ação estrita. Como há finitamente muitas políticas determinísticas, a sequência de valores de política cresce estritamente até que nenhuma ação de melhoria permaneça. Na terminação, $T V^\pi = V^\pi$, de modo que $V^\pi$ satisfaz a otimalidade de Bellman e $\pi$ é ótima.

## Algoritmo e exemplo resolvido

Inicialize qualquer política determinística estacionária $\pi_0$. Repita: avalie $V^\pi$ resolvendo $(I-\beta P_\pi)V = r_\pi$, calcule $Q^\pi(s,a)$ para todos os pares estado-ação, defina $\pi'(s)$ como uma ação maximizadora e pare se $\pi' = \pi$. Empates podem ser resolvidos mantendo a ação atual para evitar trocas desnecessárias, embora a melhoria de Howard descontada ainda convirja com desempate consistente.

Exemplo resolvido. Um MDP descontado de um único estado tem recompensa imediata $r = 40$, probabilidade de auto-laço $p = 0,8$ sob a política atual e fator de desconto $\beta = 0,5$. A avaliação de política resolve
$$V = 40 + 0,5 \times 0,8 V = 40 + 0,4V,$$
de modo que $0,6V = 40$ e $V = 40/0,6 \approx 66,67$.

Para uma comparação de melhoria de política, a ação A dá recompensa 15 e próximo valor 40, enquanto a ação B dá recompensa 10 e próximo valor 30, com $\beta = 0,5$. Então
$$Q_A = 15 + 0,5 \times 40 = 35, \qquad Q_B = 10 + 0,5 \times 30 = 25,$$
de modo que a vantagem de A sobre B é $35 - 25 = 10$ e A é selecionada.

Para um MDP finito com $S = 4$ estados e $A = 3$ ações por estado, o número de políticas estacionárias determinísticas é
$$3^4 = 81.$$

## Contraexemplo

Em MDPs de recompensa média ou não descontados multicadeia, a iteração de política ingênua pode ciclar ou não convergir, porque estados diferentes podem ter ganhos médios de longo prazo diferentes e a comparação de vieses é sutil. MDPs descontados evitam essa patologia porque $I-\beta P_\pi$ é sempre invertível e a melhoria de política aumenta estritamente um vetor de valor limitado. Assim, a garantia de terminação finita é específica do cenário descontado ou exige estrutura adicional em métodos de recompensa média.

Uma segunda falha é realizar a melhoria de política sem avaliação de política exata, por exemplo usando apenas valores de lookahead de um passo. Escolhas gulosas de um passo sem resolver as equações de avaliação podem oscilar entre políticas e não constituem a iteração de política de Howard. A avaliação exata de $V^\pi$ é necessária para garantir melhoria monótona.

## Erros comuns

Os estudantes frequentemente atualizam a política dentro da resolução da avaliação ou usam valores de ação antigos após alterar apenas alguns estados. A iteração de política exige uma avaliação completa da política atual antes de calcular melhorias para todos os estados. Outro erro comum é resolver $(I-\beta P_\pi)V = r_\pi$ com sinal errado ou omitir $\beta$ nas transições; a matriz tem uns na diagonal menos $\beta P_\pi$, não mais.

Um erro frequente é esquecer que o valor da avaliação de política inclui recompensas a partir do estado atual com a ação atual, de modo que a primeira recompensa não é descontada por $\beta$ na convenção padrão. Por fim, contar políticas como $|A| \times |S|$ em vez de $|A|^{|S|}$ ignora as escolhas independentes de ação por estado.

## Conceitos relacionados

A iteração de política é uma alternativa à iteração de valor para MDPs descontados e baseia-se em sistemas lineares e na equação de otimalidade de Bellman. Ela se conecta ao método simplex de programação linear por meio da estrutura primal-dual da formulação de PL, e seu passo de melhoria gulosa reaparece no aprendizado por reforço e na iteração de política de recompensa média.
