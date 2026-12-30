# Filas de prioridade não preemptivas e regra cμ

Filas de prioridade atendem clientes de diferentes classes de acordo com uma disciplina de prioridade, e não pela ordem de chegada. Em uma fila não preemptiva com um único servidor, um cliente que já está em atendimento termina antes que o cliente de maior prioridade em espera comece a ser atendido. A regra $c\mu$ ordena as classes pelo produto entre o custo de espera por unidade de tempo e a taxa de atendimento, e a decomposição de tempo residual de Pollaczek-Khinchine se estende para fornecer os tempos de espera de cada classe de prioridade.

## Definição e notação

Sejam as classes $k = 1, \dots, m$ com taxa de chegada de Poisson $\lambda_k$, taxa de atendimento exponencial independente $\mu_k$ e custo de espera $c_k > 0$ por unidade de tempo em espera. Suponha atendimento não preemptivo com ordem de prioridade estrita $1, 2, \dots, m$. A utilização total é $\rho = \sum_k \rho_k$ com $\rho_k = \lambda_k/\mu_k$, e a estabilidade exige $\rho < 1$. Para a classe $k$ com atendimento exponencial, defina o tempo médio residual de atendimento de uma chegada aleatória:
$$W_0 = \sum_{j=1}^{m} \frac{\lambda_j}{\mu_j^2}.$$
Isso é igual a $\frac{1}{2}\sum_j \lambda_j \mathbb{E}[S_j^2]$, pois $\mathbb{E}[S_j^2] = 2/\mu_j^2$ para atendimento exponencial.

Para a classe de maior prioridade, classe 1, o tempo médio de espera antes do atendimento é
$$W_1 = \frac{W_0}{1 - \rho_1}.$$
De modo mais geral, para prioridade estrita não preemptiva,
$$W_k = \frac{W_0}{(1 - \sum_{j=1}^{k-1}\rho_j)(1 - \sum_{j=1}^{k}\rho_j)}.$$
O índice $c\mu$ da classe $k$ é $c_k \mu_k$. A ordem de prioridade estática ótima atende primeiro as classes com maior $c_k\mu_k$.

## Hipóteses e dedução

As fórmulas supõem chegadas de Poisson, tempos de atendimento exponenciais independentes, um único servidor, atendimento não preemptivo, sala de espera ilimitada, processos de chegada independentes da classe e estabilidade $\rho < 1$. A regra $c\mu$ supõe adicionalmente que os custos de espera são lineares no tempo e que o objetivo minimiza o custo total ponderado de espera esperado por unidade de tempo.

A dedução da regra $c\mu$ é um argumento de troca. Considere duas classes adjacentes $a$ e depois $b$ na ordem de prioridade, com tempos de atendimento $1/\mu_a$ e $1/\mu_b$ e taxas de chegada $\lambda_a$ e $\lambda_b$. Trocar a ordem delas altera o custo ponderado de espera esperado. A diferença favorece atender a classe $a$ antes de $b$ exatamente quando $c_a \mu_a \ge c_b \mu_b$, pois cada unidade de capacidade de atendimento alocada a uma classe reduz sua espera esperada por um fator proporcional a $\mu$ e é valorada à taxa de custo $c$. Ordenar todas as classes por $c_k \mu_k$ decrescente alcança uma troca local que é globalmente ótima.

A dedução do tempo de espera usa a conservação do trabalho. Qualquer chegada observa um tempo residual de atendimento $W_0$ do cliente atualmente em atendimento e das classes de maior prioridade que podem estar esperando. Após contabilizar a fração de tempo em que o servidor está ocupado com cada classe de maior prioridade, a carga de trabalho vista pela classe $k$ quando começa a esperar satisfaz o balanço recursivo que produz o produto no denominador. Para a classe 1 não há classes de maior prioridade, então apenas a utilização da própria classe $\rho_1$ entra no denominador $1-\rho_1$, enquanto as classes de menor prioridade não atrasam a classe 1, pois a classe 1 nunca fica na fila atrás delas. Observe que $W_1$ é o tempo de espera antes do atendimento e exclui o tempo de atendimento da própria classe 1.

## Algoritmo e exemplo resolvido

Calcule o índice $c_k\mu_k$ de cada classe e ordene as classes em ordem decrescente para aplicar a regra $c\mu$. Para os tempos de espera, calcule $W_0 = \sum_k \lambda_k/\mu_k^2$ na unidade de tempo das taxas, depois aplique $W_k = W_0/[(1-\sum_{j<k}\rho_j)(1-\sum_{j\le k}\rho_j)]$ e converta para a unidade de tempo desejada, se necessário.

Exemplo resolvido. A classe 1 tem custo de espera $c_1 = 10$ e taxa de atendimento $\mu_1 = 12$ tarefas por hora, então seu índice é $c_1\mu_1 = 120$. A classe 2 tem $c_2 = 6$ e $\mu_2 = 15$, então seu índice é 90. A diferença entre os índices é $120 - 90 = 30$, favorecendo a classe 1 como de maior prioridade.

Para os tempos de espera, suponha que a classe 1 tenha $\lambda_1 = 5$ e $\mu_1 = 20$ por hora, enquanto a classe 2 tenha $\lambda_2 = 3$ e $\mu_2 = 10$ por hora. Então
$$W_0 = \frac{5}{20^2} + \frac{3}{10^2} = \frac{5}{400} + \frac{3}{100} = 0{,}0125 + 0{,}0300 = 0{,}0425 \text{ horas}.$$
Em minutos, isso é $0{,}0425 \times 60 = 2{,}55$ minutos. A utilização da classe 1 é $\rho_1 = 5/20 = 0{,}25$, então seu tempo médio de espera é
$$W_1 = \frac{2{,}55}{1 - 0{,}25} = \frac{2{,}55}{0{,}75} = 3{,}40 \text{ minutos}.$$

## Contraexemplo

Aplicar a regra $c\mu$ quando os tempos de atendimento não são exponenciais e os custos de espera são não lineares pode falhar. Com atendimento não exponencial, o segundo momento do tempo de atendimento de cada classe entra no objetivo de prioridade, então ordenar apenas por $c_k\mu_k$ ignora a variabilidade do atendimento. Uma classe com custo de espera mais barato, mas variância de atendimento enorme, pode impor um atraso residual maior às outras classes do que o índice prevê.

Uma segunda falha é usar a fórmula de espera de prioridade para uma disciplina preemptiva. Sob prioridade preemptiva com retomada, uma chegada de alta prioridade interrompe o atendimento em andamento, então um cliente da classe 1 nunca espera por um cliente de menor prioridade que já está em atendimento. A fórmula não preemptiva $W_1 = W_0/(1-\rho_1)$ inclui o atendimento residual das classes de menor prioridade por meio de $W_0$ e, portanto, superestima a espera preemptiva.

## Erros comuns

Os estudantes frequentemente escrevem o índice $c\mu$ como $c/\mu$ em vez de $c\mu$. Como $\mu$ é a taxa de atendimento, um $\mu$ maior significa tempo de atendimento mais curto e índice mais alto, então uma classe com alto custo de espera e atendimento rápido recebe a prioridade máxima.

Outro erro é esquecer que apenas $\rho_1$ aparece no denominador para a classe de maior prioridade. Incluir a utilização total em $W_1$ conta incorretamente atrasos de classes de menor prioridade que a classe 1 nunca experimenta. Os estudantes também calculam o tempo de espera em vez do tempo de permanência; o tempo total no sistema adiciona o tempo médio de atendimento da própria classe $1/\mu_k$.

## Conceitos relacionados

As filas de prioridade estendem a análise de tempo residual de Pollaczek-Khinchine de $M/G/1$ para múltiplas classes e se conectam ao escalonamento e à alocação de recursos baseada em custo. Elas se apoiam na lei de Little e na utilização, e aparecem em operações de serviços, modelos de triagem hospitalar e engenharia de tráfego em telecomunicações.
