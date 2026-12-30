# Filas M/M/c com múltiplos servidores e fórmula Erlang C

A fila $M/M/c$ generaliza a fila de servidor único para $c$ servidores idênticos em paralelo compartilhando uma única fila de espera. As chegadas seguem um processo de Poisson e cada servidor trabalha de forma independente a uma taxa exponencial $\mu$. Com carga oferecida $a = \lambda/\mu$, a estabilidade exige $a < c$ ou, equivalentemente, utilização por servidor $\rho = a/c < 1$. A fórmula Erlang C fornece a probabilidade estacionária de que um cliente que chega tenha de esperar porque todos os servidores estão ocupados.

## Definição e notação

Há $c \ge 1$ servidores idênticos, chegadas de Poisson a uma taxa $\lambda$, serviço exponencial a uma taxa $\mu$ por servidor, capacidade de fila ilimitada e disciplina por ordem de chegada. Defina a carga oferecida $a = \lambda/\mu$ e a utilização por servidor $\rho = \lambda/(c\mu) = a/c$. O número no sistema é um processo de nascimento e morte com taxas de nascimento $\lambda_n = \lambda$ e taxas de morte
$$\mu_n = \begin{cases} n\mu, & 1 \le n \le c, \\ c\mu, & n > c. \end{cases}$$
A probabilidade estacionária de sistema vazio é
$$P_0 = \left[ \sum_{n=0}^{c-1} \frac{a^n}{n!} + \frac{a^c}{c!(1-\rho)} \right]^{-1}.$$
Para $0 \le n \le c$, $P_n = P_0 a^n/n!$ e para $n > c$, $P_n = P_0 a^n/(c! c^{n-c})$. A probabilidade Erlang C de espera é
$$C(c,a) = \frac{a^c}{c!(1-\rho)} P_0.$$

## Hipóteses e dedução

O modelo assume chegadas de Poisson, tempos de serviço exponenciais independentes em servidores idênticos, uma única fila compartilhada, sala de espera ilimitada e estabilidade $\lambda < c\mu$. Os servidores nunca ficam ociosos enquanto há clientes esperando, e a ordem de atendimento é por ordem de chegada, embora o número estacionário no sistema não dependa da ordem entre servidores idênticos.

O equilíbrio entre os estados $n-1$ e $n$ fornece $\lambda P_{n-1} = \mu_n P_n$. Para $n \le c$, $\mu_n = n\mu$, logo $P_n = (\lambda/\mu)^n P_0/n! = a^n P_0/n!$. Para $n > c$, $\mu_n = c\mu$, logo
$$P_n = \frac{\lambda}{c\mu} P_{n-1} = \rho P_{n-1},$$
o que produz o decaimento geométrico $P_n = P_{n-c} \rho^{n-c}$ acima de $c$. Normalizando as duas partes, obtém-se a fórmula de $P_0$, em que a cauda infinita é uma série geométrica que soma $a^c/[c!(1-\rho)]$.

A fórmula Erlang C é igual à probabilidade de que todos os $c$ servidores estejam ocupados, que é $\sum_{n=c}^{\infty} P_n$. Somando a cauda geométrica a partir de $n=c$, obtém-se
$$\sum_{n=c}^{\infty} P_n = P_0 \frac{a^c}{c!} \sum_{k=0}^{\infty} \rho^k = P_0 \frac{a^c}{c!(1-\rho)}.$$
Pela propriedade PASTA (chegadas de Poisson veem médias temporais), a probabilidade estacionária de que todos os servidores estejam ocupados é igual à probabilidade de que uma nova chegada espere. Os clientes em espera formam fila atrás dos $c$ em atendimento, logo $L_q = C(c,a)\,\rho/(1-\rho)$ e o tempo médio de espera decorre da lei de Little, $W_q = L_q/\lambda$.

## Algoritmo e exemplo resolvido

Verifique $a < c$, calcule $P_0$ somando os termos finitos $a^n/n!$ para $n=0,\dots,c-1$ e adicionando o termo de cauda $a^c/[c!(1-\rho)]$, inverta para obter $P_0$ e então multiplique o termo de cauda por $P_0$ para obter Erlang C. A partir de Erlang C, calcule o comprimento da fila e o tempo de espera, se necessário.

Exemplo resolvido. Uma fila $M/M/2$ tem taxa de chegada $\lambda = 9$ clientes por hora e cada um de seus 2 servidores trabalha a uma taxa $\mu = 6$ clientes por hora. Então $a = 9/6 = 1,5$ e
$$\rho = \frac{9}{2 \times 6} = 0,75.$$
A soma para $P_0$ é
$$\sum_{n=0}^{1} \frac{1,5^n}{n!} + \frac{1,5^2}{2!(1-0,75)} = 1 + 1,5 + \frac{2,25}{0,50} = 1 + 1,5 + 4,5 = 7.$$
Assim, $P_0 = 1/7 \approx 0,1429$. A probabilidade de espera Erlang C é
$$C(2,1,5) = \frac{4,5}{7} = 0,6429.$$
Portanto, cerca de 64,29 por cento das chegadas precisam esperar. Com $C \approx 0,6429$, o comprimento médio da fila é $L_q = C \rho/(1-\rho) = 0,6429 \times 0,75/0,25 \approx 1,93$ clientes.

## Contraexemplo

Se $\lambda \ge c\mu$, o sistema é instável e não existe distribuição estacionária. Para $\lambda = 15$, $\mu = 6$ e $c = 2$, a carga oferecida é $2,5 > 2$ e a utilização seria 1,25. O termo $1-\rho$ é negativo, logo a fórmula de normalização tem uma cauda negativa e a expressão Erlang C não faz sentido. As filas crescem sem limite.

Uma segunda falha é usar Erlang C para um sistema com perdas sem sala de espera. Quando as chegadas bloqueadas são perdidas em vez de enfileiradas, a probabilidade de bloqueio relevante é Erlang B, não Erlang C. As normalizações diferem porque Erlang B trunca o espaço de estados em $c$ em vez de somar uma cauda geométrica.

## Erros comuns

Um erro frequente calcula a utilização como $\rho = \lambda/\mu$ sem dividir por $c$. Em uma fila $M/M/c$ com $c>1$, a capacidade total de serviço é $c\mu$, logo $\rho = \lambda/(c\mu)$, enquanto a carga oferecida $a = \lambda/\mu$ aparece nas fórmulas de $P_n$.

Outro erro esquece o fatorial no termo de cauda ou usa $a$ onde deveria aparecer $\rho$. O termo de cauda é $a^c/[c!(1-\rho)]$: $a$ vem do produto de nascimento e morte e $1-\rho$ vem da soma da cauda geométrica acima de $c$ servidores. Os estudantes também aplicam Erlang C a um sistema com buffer finito ou a servidores com taxas não idênticas.

## Conceitos relacionados

A fila $M/M/c$ estende o equilíbrio de nascimento e morte de $M/M/1$ e se conecta à fórmula de perdas Erlang B quando a capacidade do buffer é igual ao número de servidores. Erlang C fundamenta calculadoras de dimensionamento de pessoal para call centers e sistemas de atendimento, enquanto redes de filas e filas com prioridade se baseiam no comportamento de múltiplos servidores e na lei de Little.
