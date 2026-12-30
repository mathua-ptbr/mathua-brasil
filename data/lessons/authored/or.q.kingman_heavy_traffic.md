# Aproximação de Kingman para G/G/1 e tráfego intenso

Filas $G/G/1$ gerais com distribuições de chegada e de serviço arbitrárias raramente têm fórmulas exatas de desempenho em forma fechada. A aproximação de Kingman estima o tempo médio de espera a partir da taxa de chegada, da taxa de serviço e dos coeficientes de variação ao quadrado dos tempos entre chegadas e dos tempos de serviço. Ela coincide com os valores exatos de $M/M/1$ e captura a explosão em tráfego intenso quando a utilização se aproxima de um, o que a torna uma ferramenta padrão de planejamento rápido de capacidade.

## Definição e notação

Para uma fila de servidor único com tempos entre chegadas e tempos de serviço estacionários gerais, sejam $\lambda$ a taxa de chegada, $\mu$ a taxa de serviço, $\rho = \lambda/\mu$ a intensidade de tráfego, $c_a^2 = \operatorname{Var}(A)/\mathbb{E}[A]^2$ o coeficiente de variação ao quadrado dos tempos entre chegadas e $c_s^2 = \operatorname{Var}(S)/\mathbb{E}[S]^2$ o coeficiente de variação ao quadrado dos tempos de serviço. A aproximação de Kingman para o tempo médio de espera na fila é
$$W_q \approx \frac{\rho}{1-\rho} \cdot \frac{c_a^2 + c_s^2}{2} \cdot \frac{1}{\mu}.$$
Equivalentemente, em termos do tempo médio de serviço $s = 1/\mu$, $W_q \approx \frac{\rho}{1-\rho} \frac{c_a^2+c_s^2}{2} s$. O comprimento médio da fila decorre da lei de Little:
$$L_q = \lambda W_q \approx \frac{\rho}{1-\rho} \cdot \frac{c_a^2 + c_s^2}{2} \cdot \frac{\lambda}{\mu} = \rho^2 \frac{c_a^2+c_s^2}{2(1-\rho)}.$$
Para chegadas e serviços exponenciais, $c_a^2 = c_s^2 = 1$, de modo que a fórmula se reduz a $W_q = \rho/(\mu(1-\rho)) = \rho/(\mu-\lambda)$, o tempo de espera exato de $M/M/1$. Em tráfego intenso com $\rho = 0,9$, o prefator $\rho/(1-\rho)$ é igual a 9.

## Hipóteses e dedução

A fórmula de Kingman pressupõe uma fila estacionária de servidor único com variância finita de chegada e de serviço, estabilidade $\rho < 1$, tempos entre chegadas independentes e tempos de serviço independentes, e dependência geral entre os processos de chegada e de serviço apenas por meio da taxa. Trata-se de uma aproximação, não de uma identidade exata, a menos que o processo de chegada seja de Poisson e o serviço seja exponencial. Ela se torna assintoticamente exata em tráfego intenso sob condições amplas (o limite de difusão de tráfego intenso) e é precisa para utilização moderada quando os termos de variância são bem medidos.

A decomposição vem da estrutura de valor médio de Pollaczek-Khinchine com duas fontes de variabilidade. Em uma fila $M/G/1$, a fórmula do tempo de espera é $\lambda \mathbb{E}[S^2]/[2(1-\rho)] = [\rho/(1-\rho)][(1+c_s^2)/2](1/\mu)$ porque $c_a^2 = 1$ para chegadas de Poisson. Kingman simetriza a variabilidade substituindo $(1+c_s^2)/2$ por $(c_a^2+c_s^2)/2$, de modo que a variabilidade das chegadas e a variabilidade do serviço contribuam igualmente. Para $M/M/1$, tanto $c_a^2$ quanto $c_s^2$ são iguais a um e a fórmula é exata. Quando as chegadas são determinísticas, $c_a^2 = 0$ e a aproximação prevê espera menor do que para chegadas de Poisson, refletindo uma entrada mais suave. Quando o serviço é determinístico, $c_s^2 = 0$ reduz a espera em relação ao serviço exponencial com a mesma média.

Em tráfego intenso, $\rho \to 1$ e o prefator $1/(1-\rho)$ domina. O tempo de espera escala como $\rho/(1-\rho)$ vezes a variabilidade residual média. Em $\rho = 0,9$, uma fila é altamente sensível à utilização: um pequeno aumento na taxa de chegada ou no tempo de serviço provoca um grande aumento no tempo de espera. Esse comportamento motiva margens de capacidade e redução de variabilidade em sistemas de serviço.

## Algoritmo e exemplo resolvido

Estime a taxa de chegada $\lambda$, a taxa de serviço $\mu$ e os coeficientes de variação ao quadrado $c_a^2$ e $c_s^2$ a partir dos dados. Verifique $\rho = \lambda/\mu < 1$, calcule a variabilidade média $(c_a^2+c_s^2)/2$, avalie $W_q$ na unidade de tempo de $1/\mu$ e converta para minutos ou horas conforme necessário. Para o comprimento da fila, use a lei de Little $L_q = \lambda W_q$, garantindo que a taxa de chegada use a mesma unidade de tempo que $W_q$.

Exemplo resolvido. Uma fila $G/G/1$ tem taxa de chegada $\lambda = 16$ e taxa de serviço $\mu = 20$ clientes por hora, coeficiente de variação ao quadrado das chegadas $c_a^2 = 1$ e coeficiente de variação ao quadrado do serviço $c_s^2 = 2$. A utilização é $\rho = 16/20 = 0,8$. A aproximação de Kingman dá
$$W_q \approx \frac{0,8}{1-0,8} \cdot \frac{1+2}{2} \cdot \frac{1}{20} \text{ horas} = 4 \times 1,5 \times \frac{1}{20} = 0,3 \text{ horas} = 18,00 \text{ minutos}.$$
O comprimento médio da fila decorre da lei de Little: $L_q = \lambda W_q$ com $\lambda$ por hora e $W_q = 0,3$ horas dá $L_q = 16 \times 0,3 = 4,80$ clientes.

Para um caso de tráfego intenso com utilização $\rho = 0,9$, tempo médio de serviço $s = 5$ minutos, $c_a^2 = 1$ e $c_s^2 = 3$, a variabilidade média é $(1+3)/2 = 2$. Então
$$W_q \approx 9 \times 2 \times 5 = 90,00 \text{ minutos}.$$
O fator $9 = \rho/(1-\rho)$ mostra por que uma fila próxima da saturação acumula tempos de espera dramáticos.

## Contraexemplo

A aproximação de Kingman pode ser imprecisa quando os processos de chegada ou de serviço têm forte autocorrelação ou dependência de longo alcance. Um processo de serviço com lotes intermitentes tem tempos de serviço correlacionados, de modo que a variância de uma soma ao longo de muitos clientes cresce mais rápido que linearmente no número de clientes. A aproximação usa apenas a variância marginal e ignora essa correlação, muitas vezes subestimando substancialmente o atraso na fila. De modo semelhante, um único fluxo de chegadas determinístico com picos periódicos pode ter variância marginal baixa, mas produzir rajadas sincronizadas que aumentam a espera em relação à fórmula.

A fórmula também falha quando $\rho \ge 1$. Em $\rho = 1,2$, o prefator $\rho/(1-\rho) = -6$ produz tempo de espera negativo, o que é impossível. A fila é instável e o tempo médio de espera de longo prazo é infinito. A escala de tráfego intenso $1/(1-\rho)$ aplica-se apenas na região estável $\rho < 1$.

## Erros comuns

Os estudantes frequentemente substituem os desvios padrão $c_a, c_s$ em vez dos coeficientes de variação ao quadrado $c_a^2, c_s^2$, tornando o termo de variabilidade pequeno demais ou misturando unidades. A fórmula usa coeficientes ao quadrado porque a variabilidade no segundo momento de Pollaczek-Khinchine é medida pela variância.

Outro erro é usar $\rho/(1-\rho)$ com a intensidade de tráfego expressa em porcentagem ou usar a capacidade total de serviço em vez do $1/\mu$ de servidor único. Por fim, tratar a estimativa de Kingman como exata para qualquer fila $G/G/1$ ignora seu caráter aproximado; para alta precisão com entrada correlacionada ou não estacionária, são necessárias simulação de eventos discretos ou aproximações de filas adaptadas a esses processos.

## Conceitos relacionados

A aproximação de Kingman generaliza os tempos de espera de Pollaczek-Khinchine e de $M/M/1$ para variabilidade geral de chegada e de serviço. Ela é usada em planejamento de capacidade, projeto de sistemas de serviço e como primeira verificação para modelos de redes de filas ou de simulação, e sua escala de tráfego intenso se conecta a aproximações de difusão de filas.
