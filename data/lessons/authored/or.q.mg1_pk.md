# Fila M/G/1 e fórmula de Pollaczek-Khinchine

A fila $M/G/1$ mantém chegadas de Poisson e um único servidor, mas permite uma distribuição geral do tempo de serviço com média e variância finitas. A fórmula de Pollaczek-Khinchine expressa o tempo médio de espera em termos dos dois primeiros momentos do tempo de serviço e da intensidade de tráfego. Ela mostra que, com média fixa do tempo de serviço, maior variabilidade no tempo de serviço aumenta a espera dos clientes.

## Definição e notação

As chegadas formam um processo de Poisson com taxa $\lambda$, os tempos de serviço $S$ são variáveis aleatórias independentes e identicamente distribuídas com média $\mathbb{E}[S]$ e segundo momento $\mathbb{E}[S^2]$, e há um único servidor com disciplina primeiro a chegar, primeiro a ser atendido. A intensidade de tráfego é $\rho = \lambda \mathbb{E}[S]$ e a estabilidade exige $\rho < 1$. O tempo médio de espera na fila de Pollaczek-Khinchine é
$$W_q = \frac{\lambda \mathbb{E}[S^2]}{2(1-\rho)}.$$
Se o tempo de serviço tem média $s$ e variância $v$, então $\mathbb{E}[S^2] = v + s^2$, logo
$$W_q = \frac{\lambda (v + s^2)}{2(1-\lambda s)}.$$
Para um serviço com coeficiente de variação ao quadrado $C_s^2 = v/s^2$, a fórmula se torna $W_q = \rho(1+C_s^2)/(2(\mu-\lambda))$ quando a taxa de serviço é $\mu = 1/s$. O número médio na fila decorre da lei de Little, $L_q = \lambda W_q$.

## Hipóteses e dedução

A fórmula pressupõe chegadas de Poisson, tempos de serviço independentes e identicamente distribuídos com segundo momento finito, um único servidor, sala de espera ilimitada e estabilidade $\lambda \mathbb{E}[S] < 1$. Diferentemente de $M/M/1$, ela não exige serviço exponencial, mas as distribuições do tempo de espera e os momentos de ordem superior exigem uma análise mais detalhada. A disciplina FCFS é usada para o tempo de espera individual; o comprimento médio da fila e a espera média são insensíveis à ordem que preserva o trabalho sob certas condições.

A dedução usa teoria da renovação e a cadeia de Markov embutida nos instantes de partida. Considere um cliente que parte e seja $N$ o número de clientes deixados para trás. O tempo de espera do próximo cliente é a soma dos tempos de serviço desses $N$ clientes se $N > 0$ e zero se $N = 0$. Tomando esperanças e usando o fato de que as chegadas de Poisson veem médias temporais, obtém-se
$$W_q = \mathbb{E}[N]\mathbb{E}[S] + \text{correção residual}.$$
Mais precisamente, o tempo médio de espera se decompõe no tempo residual médio do cliente em atendimento visto na chegada mais a carga de trabalho média dos clientes já na fila. O tempo de serviço residual médio para um processo de renovação é $\mathbb{E}[S^2]/(2\mathbb{E}[S])$ e está presente com probabilidade igual à utilização do servidor $\rho = \lambda\mathbb{E}[S]$. Portanto, a contribuição residual escalonada é $\rho \mathbb{E}[S^2]/(2\mathbb{E}[S])$ e a lei de Little converte a carga da fila em $\lambda W_q \mathbb{E}[S]$. Resolvendo
$$W_q = \lambda W_q \mathbb{E}[S] + \frac{\lambda \mathbb{E}[S^2]}{2}$$
para $W_q$, obtém-se $W_q = \lambda \mathbb{E}[S^2]/[2(1-\rho)]$.

O termo de variância em $\mathbb{E}[S^2] = v + s^2$ mostra por que a variabilidade importa. Para média fixa $s$, um tempo de serviço determinístico tem $v = 0$ e reduz à metade o tempo de espera do $M/M/1$, no qual $v = s^2$ e $C_s^2 = 1$. Variância maior aumenta a espera mesmo que o trabalho médio de serviço permaneça inalterado.

## Algoritmo e exemplo resolvido

Verifique a estabilidade $\lambda \mathbb{E}[S] < 1$, calcule o segundo momento do serviço a partir da média e da variância, avalie $W_q$ na unidade de tempo dos tempos de serviço, converta para as unidades desejadas se necessário e então calcule $L_q = \lambda W_q$ usando unidades compatíveis de taxa de chegada. Converta a taxa de chegada para a unidade do tempo de serviço antes de multiplicar se $\lambda$ estiver por hora e o serviço em minutos.

Exemplo resolvido. Uma fila $M/G/1$ recebe $\lambda = 6$ chegadas por hora. O tempo de serviço tem média $s = 5$ minutos e variância $v = 25$ minutos ao quadrado. Converta para minutos: a taxa de chegada é $6/60 = 0,1$ por minuto. A intensidade de tráfego é $\rho = (6/60) \times 5 = 0,5$. O segundo momento é
$$\mathbb{E}[S^2] = v + s^2 = 25 + 25 = 50 \text{ minutos}^2.$$
Pollaczek-Khinchine fornece
$$W_q = \frac{0,1 \times 50}{2(1 - 0,5)} = \frac{5}{1} = 5,00 \text{ minutos}.$$
Aqui o coeficiente de variação ao quadrado é $C_s^2 = 25/25 = 1$, então o serviço é tão variável quanto o exponencial e isso coincide com o tempo de espera $M/M/1$ dado por $\rho/(\mu-\lambda)$.

Se o serviço médio é $s = 4$ minutos e o coeficiente de variação ao quadrado é $C_s^2 = 0$ (serviço determinístico) com taxa de chegada $\lambda = 6$ por hora, então $\rho = 6 \times 4/60 = 0,4$ e $\mu = 15$ por hora. Usando a forma com $C_s^2$ convertida para minutos, obtém-se
$$W_q = \frac{\rho(1+C_s^2)}{2(\mu-\lambda)} = \frac{0,4 \times 1}{2(15-6)} \text{ horas} = \frac{0,4}{18} \times 60 \approx 1,33 \text{ minutos}.$$

## Contraexemplo

A fórmula exige segundo momento finito do tempo de serviço. Suponha que os tempos de serviço sigam uma distribuição de cauda pesada com variância infinita, como uma distribuição de Pareto com expoente de cauda entre um e dois. O tempo médio de serviço pode ser finito, mas $\mathbb{E}[S^2] = \infty$ e a fórmula de Pollaczek-Khinchine diverge, prevendo tempo médio de espera infinito mesmo quando a intensidade de tráfego é menor que um. Tempo médio de serviço finito não basta; o segundo momento precisa existir.

Uma segunda falha é usar a fórmula quando $\rho \ge 1$. Se $\lambda \mathbb{E}[S] \ge 1$, o denominador $1-\rho$ é zero ou negativo. A fila é instável e o tempo médio de espera é infinito, então um resultado algébrico negativo obtido ao substituir $\rho > 1$ é inválido.

## Erros comuns

Os estudantes frequentemente esquecem de converter as unidades da taxa de chegada quando o tempo de serviço está em minutos. Uma taxa de 6 por hora é 0,1 por minuto, não 6 por minuto. Outro erro comum é usar apenas a variância como $\mathbb{E}[S^2]$, omitindo $s^2$; o segundo momento é sempre $\operatorname{Var}(S) + (\mathbb{E}[S])^2$.

Um erro conceitual frequente afirma que Pollaczek-Khinchine exige serviço exponencial. Ela se aplica a qualquer distribuição de serviço com segundo momento finito e se reduz à fórmula $M/M/1$ quando $C_s^2 = 1$. Os estudantes também confundem $W_q$ com o tempo total de permanência $W = W_q + \mathbb{E}[S]$, esquecendo o próprio tempo de serviço do cliente.

## Conceitos relacionados

A fórmula $M/G/1$ generaliza $M/M/1$ substituindo o serviço sem memória pela média e pela variância. Ela é a base para a aproximação G/G/1 de Kingman e para filas com prioridades não preemptivas, nas quais o tempo de serviço residual determina os tempos de espera por prioridade antes que os termos específicos de cada classe sejam adicionados.
