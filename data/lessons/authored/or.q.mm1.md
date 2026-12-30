# Fila M/M/1 de nascimento e morte e estabilidade

A fila $M/M/1$ é a fila de tempo contínuo mais simples, com chegadas de Poisson, tempos de serviço exponenciais e um único servidor. Seu estado é o número de clientes no sistema e as transições ocorrem apenas entre estados vizinhos, formando um processo de nascimento e morte. A estabilidade exige que a taxa de chegada seja estritamente menor que a taxa de serviço. No estado estacionário, o número no sistema tem distribuição geométrica e todas as medidas médias de desempenho decorrem da intensidade de tráfego.

## Definição e notação

As chegadas formam um processo de Poisson com taxa $\lambda > 0$ clientes por unidade de tempo e os tempos de serviço são variáveis aleatórias exponenciais independentes com taxa $\mu > 0$ por servidor. Há um único servidor e sala de espera ilimitada com disciplina primeiro a chegar, primeiro a ser atendido. A intensidade de tráfego é
$$\rho = \frac{\lambda}{\mu}.$$
A estabilidade exige $\rho < 1$. No estado estacionário, a probabilidade de $n$ clientes no sistema é
$$P_n = (1-\rho)\rho^n, \qquad n = 0,1,2,\dots$$
O número médio no sistema, o número médio em espera, o tempo médio de permanência e o tempo médio de espera são
$$L = \frac{\rho}{1-\rho} = \frac{\lambda}{\mu-\lambda}, \qquad L_q = \frac{\rho^2}{1-\rho} = \frac{\lambda^2}{\mu(\mu-\lambda)},$$
$$W = \frac{1}{\mu-\lambda}, \qquad W_q = \frac{\rho}{\mu-\lambda} = \frac{\lambda}{\mu(\mu-\lambda)}.$$

## Hipóteses e dedução

O modelo assume chegadas de Poisson (tempos entre chegadas sem memória), tempos de serviço exponenciais (serviço sem memória), um único servidor, capacidade de fila ilimitada, população de chamada infinita e processos de chegada e serviço independentes. Assume que a fila é estável, de modo que existe uma distribuição estacionária.

O número no sistema é um processo de nascimento e morte com taxa de nascimento $\lambda_n = \lambda$ para todo $n \ge 0$ e taxa de morte $\mu_n = \mu$ para todo $n \ge 1$. O balanço global entre os estados $n-1$ e $n$ dá $\lambda P_{n-1} = \mu P_n$, logo $P_n = \rho P_{n-1}$ e, por indução, $P_n = \rho^n P_0$. A normalização exige
$$\sum_{n=0}^{\infty} P_n = P_0 \sum_{n=0}^{\infty} \rho^n = \frac{P_0}{1-\rho} = 1,$$
que converge exatamente quando $\rho < 1$. Portanto $P_0 = 1-\rho$ e $P_n = (1-\rho)\rho^n$.

O número esperado no sistema é a média de uma distribuição geométrica nos inteiros não negativos:
$$L = \sum_{n=0}^{\infty} n(1-\rho)\rho^n = \frac{\rho}{1-\rho}.$$
O comprimento da fila $L_q$ conta os clientes além do que está em serviço, logo $L_q = L - (1-P_0) = L - \rho = \rho^2/(1-\rho)$. As leis de Little $W = L/\lambda$ e $W_q = L_q/\lambda$ fornecem então as fórmulas de tempo. Equivalentemente, a fração $1-\rho$ das chegadas encontra o sistema vazio e entra em serviço imediatamente; a fração restante espera.

Em $\rho \ge 1$, as chegadas ocorrem pelo menos tão rápido quanto o servidor consegue processá-las e a fila tende ao infinito com probabilidade um; as fórmulas com $\mu - \lambda \le 0$ são inválidas.

## Algoritmo e exemplo resolvido

Verifique a estabilidade $\lambda < \mu$ primeiro, calcule $\rho = \lambda/\mu$, depois calcule $L = \rho/(1-\rho)$ ou $\lambda/(\mu-\lambda)$ e obtenha $L_q, W, W_q$ usando a lei de Little ou as formas fechadas. Certifique-se de que as unidades de tempo de $\lambda$ e $\mu$ coincidem; se $\lambda$ é por hora, $W$ está em horas.

Exemplo resolvido. Uma fila $M/M/1$ tem taxa de chegada $\lambda = 12$ tarefas por hora e taxa de serviço $\mu = 20$ tarefas por hora. A intensidade de tráfego é
$$\rho = \frac{12}{20} = 0{,}60.$$
O número médio no sistema é
$$L = \frac{0{,}60}{1-0{,}60} = \frac{0{,}60}{0{,}40} = 1{,}50 \text{ tarefas}.$$
O número médio em espera é
$$L_q = \frac{0{,}60^2}{0{,}40} = \frac{0{,}36}{0{,}40} = 0{,}90 \text{ tarefas}.$$
Então $W = L/\lambda = 1{,}50/12$ horas $= 7{,}5$ minutos e $W_q = 0{,}90/12$ horas $= 4{,}5$ minutos.

Se os parâmetros mudarem para $\lambda = 10$ e $\mu = 12$, então $\rho = 10/12 \approx 0{,}8333$, $L = 10/(12-10) = 5$ tarefas e $L_q = 100/(12 \times 2) = 100/24 \approx 4{,}17$ tarefas.

## Contraexemplo

Aplicar a fórmula do estado estacionário com $\lambda = 15$ e $\mu = 10$ dá $\rho = 1{,}5$, $L = 1{,}5/(1-1{,}5) = -3$ e $W = 1/(10-15) = -0{,}2$. Esses valores negativos não fazem sentido; eles surgem porque a série geométrica $P_0\sum \rho^n$ diverge e não existe distribuição estacionária. A fila cresce sem limite e o tempo médio de espera em um horizonte longo aumenta linearmente.

Um segundo contraexemplo é usar a fórmula geométrica para um sistema com buffer finito ou com uma distribuição de serviço diferente. Se o buffer tem capacidade $K$, o espaço de estados é truncado e a probabilidade de bloqueio altera a normalização para uma soma geométrica finita. Se o serviço não é sem memória, o estado de Markov deve acompanhar o tempo de serviço decorrido e $P_n = (1-\rho)\rho^n$ pode não valer.

## Erros comuns

Os estudantes frequentemente confundem $\rho$ com a utilização de todo o sistema, incluindo a fila; em $M/M/1$ o único servidor está ocupado com probabilidade $\rho$, que é igual a um menos a probabilidade de estar vazio. Outro erro é reportar $L_q$ como $L - 1$; o servidor está ocupado apenas com probabilidade $\rho$, logo $L - L_q = \rho$, e não sempre um.

Um erro comum é usar $\lambda/(\mu-\lambda)$ como tempo de espera na fila em vez de no sistema. O tempo de espera na fila é $\rho/(\mu-\lambda)$ e o tempo de permanência inclui o serviço, dando $1/(\mu-\lambda)$. Por fim, aplicar as fórmulas em $\rho = 1$ causa divisão por zero; a fila crítica não tem limite estacionário.

## Conceitos relacionados

A fila $M/M/1$ introduz o balanço de nascimento e morte usado por $M/M/c$ e por sistemas de perda com buffer finito. Sua extensão de Pollaczek-Khinchine remove a hipótese de serviço exponencial para os tempos médios de espera, enquanto a aproximação de Kingman generaliza para variabilidade geral de chegada e serviço.
