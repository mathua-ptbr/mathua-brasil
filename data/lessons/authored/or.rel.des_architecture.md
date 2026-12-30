# Simulação de eventos discretos e agendamento por calendário de eventos

A simulação de eventos discretos avança um relógio de um instante de evento para o próximo, em vez de percorrer incrementos fixos de tempo. Os eventos são armazenados em um calendário de eventos ordenado pelo instante agendado, frequentemente implementado como uma fila de prioridades ou heap, e a simulação processa o evento mais cedo, atualiza o estado e agenda eventos futuros. Essa arquitetura de próximo evento evita o erro de discretização e trata com eficiência sistemas cujo estado muda apenas em épocas de evento.

## Definição e notação

Uma simulação de eventos discretos mantém um relógio de simulação $t$, variáveis de estado do sistema, um conjunto de tipos de evento e uma lista de eventos (calendário) de registros $(t_e, \text{tipo}, \text{atributos})$. A rotina de agendamento de eventos insere um novo evento em seu instante agendado $t_e \ge t_\text{agora}$. O laço principal remove repetidamente o evento com menor $t_e$, ajusta o relógio de simulação para $t_e$, executa a atualização de estado do evento e agenda quaisquer eventos recém-gerados. Empates em instantes iguais são resolvidos por uma regra de prioridade declarada, como chegadas antes de partidas.

Para chegadas determinísticas com tempo entre chegadas $d > 0$ começando no instante $d$, os instantes de chegada são $d, 2d, 3d, \dots$ e o número até o horizonte $T$ é
$$\left\lfloor \frac{T}{d} \right\rfloor.$$
Se dois fluxos de Poisson independentes têm taxas $r_1$ e $r_2$ eventos por unidade de tempo, o fluxo superposto tem taxa $r_1 + r_2$ porque processos de Poisson se superpõem formando um processo de Poisson; o número esperado de eventos ao longo do horizonte $H$ é $(r_1+r_2)H$. Para um sistema de servidor único por ordem de chegada, se o cliente 1 chega em $a_1$, o cliente 2 chega em $a_2 \ge a_1$ e cada um exige tempo de serviço $s$, o cliente 1 termina em $a_1 + s$, o cliente 2 começa em $\max(a_2, a_1+s)$ e conclui em $\max(a_2, a_1+s)+s$.

## Hipóteses e dedução

A arquitetura de calendário de eventos pressupõe que o estado do sistema muda apenas em épocas discretas de evento, que os instantes dos eventos são calculáveis a partir do estado atual e de sorteios aleatórios e que a lista de eventos consegue identificar com eficiência o menor instante seguinte. Pressupõe que eventos simultâneos podem ser ordenados de forma consistente sem alterar o sistema modelado, ou que os efeitos de empate são desprezíveis. Para a contagem de chegadas determinísticas e as taxas de Poisson combinadas, pressupõe, respectivamente, tempos entre chegadas determinísticos periódicos ou fluxos de Poisson independentes. Para a fórmula FCFS, pressupõe um servidor único, sem interrupções de serviço e tempo de serviço determinístico $s$ com disciplina por ordem de chegada.

O avanço de tempo para o próximo evento é correto porque, entre instantes consecutivos de evento, nenhuma variável de estado muda em um modelo de eventos discretos. Seja $t_{k}$ o próximo instante de evento agendado após o instante atual $t$. Para todos os instantes em $[t, t_k)$ nenhum evento ocorre, então o estado permanece constante e o relógio pode saltar diretamente para $t_k$ sem perda de precisão. Processar eventos em ordem não decrescente de tempo preserva a causalidade porque qualquer evento gerado no instante $t$ tem instante pelo menos $t$, então é inserido após o instante atual e será ordenado corretamente. Um heap binário suporta inserção e extração do mínimo em tempo $O(\log m)$, onde $m$ é o número de eventos pendentes.

Para chegadas periódicas determinísticas começando no instante da primeira chegada $d$, os instantes de chegada formam uma progressão aritmética; o maior múltiplo $kd \le T$ satisfaz $k \le T/d$, logo $k = \lfloor T/d \rfloor$. Para fluxos de Poisson, as propriedades de afinamento e superposição implicam contagens independentes em intervalos disjuntos com taxa soma $r_1+r_2$, então a esperança ao longo do comprimento $H$ é linear. Para a recursão FCFS de dois clientes, o cliente 2 não pode começar antes de sua própria chegada $a_2$ nem antes de o servidor terminar o cliente 1 em $a_1 + s$, portanto o instante de início é o máximo desses dois instantes e a conclusão acrescenta $s$.

## Algoritmo e exemplo resolvido

Inicialize relógio, estado, estatísticas e eventos iniciais. Repita enquanto o calendário de eventos não estiver vazio e o instante do próximo evento não exceder o instante de parada: retire o evento de menor instante, avance o relógio, selecione o tipo de evento, atualize estado e estatísticas, agende eventos subsequentes (por exemplo, uma chegada agenda a próxima chegada e uma partida agenda o servidor ocioso ou o início do próximo serviço). Use uma fila de prioridades estável com regra de desempate. Ao terminar, calcule médias amostrais e intervalos de confiança.

Exemplo resolvido. Um fluxo de chegadas determinístico gera uma chegada a cada $d = 5$ unidades de tempo, começando no instante 5. Até o instante de simulação $T = 60$, o número de chegadas que não excede 60 é
$$\left\lfloor \frac{60}{5} \right\rfloor = 12,$$
ocorrendo nos instantes $5, 10, \dots, 60$.

Se dois fluxos de Poisson independentes têm taxas $r_1 = 7$ e $r_2 = 4$ eventos por hora ao longo de $H = 6$ horas, o fluxo combinado tem taxa 11 por hora, então o total esperado de eventos é
$$(7 + 4) \times 6 = 66 \text{ eventos}.$$

Para uma fila FCFS de servidor único, o cliente 1 chega em $a_1 = 2$, o cliente 2 chega em $a_2 = 5$ e cada serviço leva $s = 4$ unidades de tempo. O cliente 1 termina em $2 + 4 = 6$. O cliente 2 começa em $\max(5, 6) = 6$ e conclui em
$$6 + 4 = 10.$$

## Contraexemplo

A simulação com passo de tempo fixo e incremento $\Delta t$ pode perder ou ordenar incorretamente eventos que ocorrem dentro de um passo. Se duas chegadas ocorrem nos instantes 1,2 e 1,7 e um passo avança do instante 0 para o instante 2, um modelo ingênuo de passo de tempo registra ambas no instante 2, distorcendo a ordem de admissão na fila e os tempos de espera. A simulação orientada a eventos agenda ambas exatamente e as processa em ordem causal. Mesmo a simulação de próximo evento pode falhar se os empates de eventos forem tratados incorretamente; por exemplo, processar uma partida antes de uma chegada no mesmo instante em um sistema com capacidade limitada pode alterar as contagens de bloqueio, a menos que a regra de desempate corresponda ao modelo pretendido.

Um segundo contraexemplo é aplicar a fórmula determinística de piso para chegadas a chegadas aleatórias. Em um processo de Poisson com taxa $\lambda$, o número de chegadas até o instante $T$ é aleatório com média $\lambda T$ e variância $\lambda T$, não determinístico $\lfloor T/d \rfloor$. Usar o espaçamento por piso eliminaria a variabilidade das chegadas e subestimaria os atrasos de fila.

## Erros comuns

Os estudantes frequentemente incluem uma chegada no instante zero quando o processo de chegadas começa no instante $d$, errando por um na contagem. A fórmula floor(T/d) conta chegadas em d, 2d, ..., não em 0. Outro erro usa teto em vez de piso, contando uma chegada após o horizonte.

Ao processar eventos de partida e chegada no mesmo instante, um erro comum ignora o desempate e processa em ordem arbitrária da estrutura de dados. Em cálculos FCFS, os estudantes esquecem que o segundo cliente pode ter de esperar pelo primeiro e simplesmente somam chegada mais serviço, ignorando max(a2, a1+s). Por fim, combinar fluxos de Poisson pela média das taxas em vez de somá-las subestima as contagens de eventos.

## Conceitos relacionados

A simulação de eventos discretos baseia-se em modelos de filas, como a lei de Little, e em estruturas de dados, como filas de prioridades e heaps. Ela usa amostragem por transformação inversa e aceitação-rejeição para gerar instantes de evento e exige análise de saída por meio de descarte de aquecimento, médias em lotes e intervalos de confiança.
