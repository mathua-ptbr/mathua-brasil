# Notação de Kendall e lei de Little

Os modelos de filas descrevem chegadas e atendimentos aleatórios com uma notação compacta que registra o processo de chegada, a distribuição do tempo de atendimento, o número de servidores e a capacidade do sistema. Independentemente da distribuição detalhada, qualquer fila estacionária satisfaz a lei de Little, que relaciona o número médio de clientes no sistema, em longo prazo, à taxa de chegada e ao tempo médio de permanência no sistema. A lei de Little converte entre contagens de clientes e tempos de espera sem resolver as equações de balanço.

## Definição e notação

A notação de Kendall escreve uma fila como $A/S/c/K/N/D$, em que $A$ descreve a distribuição dos tempos entre chegadas, $S$ descreve a distribuição do tempo de atendimento, $c$ é o número de servidores em paralelo, $K$ é a capacidade do sistema, $N$ é a população de chamada e $D$ é a disciplina da fila. Os símbolos comuns são $M$ para tempos entre chegadas ou de atendimento exponenciais markovianos, $G$ para uma distribuição geral e $D$ para tempos determinísticos. Quando os três últimos campos assumem os valores padrão de capacidade infinita, população infinita e primeiro a chegar, primeiro a ser atendido, usa-se a forma abreviada $M/M/1$ ou $M/M/c$.

Seja $\lambda > 0$ a taxa de chegada em longo prazo, em clientes por unidade de tempo, $L$ o número médio de clientes no sistema ao longo do tempo, $L_q$ o número médio de clientes esperando na fila ao longo do tempo, $W$ o tempo médio de permanência no sistema e $W_q$ o tempo médio de espera na fila. A lei de Little afirma que
$$L = \lambda W, \qquad L_q = \lambda W_q.$$
Quando o tempo é medido em horas e o tempo de espera em minutos, converta com $1/60$ para que as unidades coincidam.

## Hipóteses e dedução

A lei de Little exige um sistema estacionário estável, com médias de longo prazo finitas, conservação de clientes (sem criação ou perda dentro da região) e limites de média temporal e de média por cliente que coincidam. Ela não pressupõe chegadas de Poisson, atendimento exponencial, clientes independentes nem qualquer disciplina de fila específica. Ela exige, sim, que chegadas e partidas se equilibrem no longo prazo, de modo que o número no sistema não cresça indefinidamente.

Considere um longo intervalo de observação $[0,T]$ durante o qual chegam $A(T)$ clientes. Para cada cliente $i$, seja $T_i$ o tempo de permanência no sistema. A integral do número de clientes no sistema ao longo do tempo conta a área sob a trajetória amostral, que também é igual à soma dos tempos de permanência dos clientes presentes, pois cada cliente contribui com uma unidade de área por unidade de tempo em que está presente:
$$\int_0^T L(t)\,dt = \sum_{i} T_i \quad \text{a menos de termos de fronteira}.$$
Dividindo por $T$, obtém-se o número médio de clientes no sistema ao longo do tempo no lado esquerdo e a taxa de chegada vezes o tempo médio de permanência no lado direito, quando $T \to \infty$. Os clientes de fronteira presentes no início ou no fim contribuem com $O(1)$ e desaparecem no limite de longo prazo. O mesmo argumento restrito aos clientes que esperam na fila fornece $L_q = \lambda W_q$.

Para sistemas em tandem ou em rede, a lei de Little se aplica ao sistema inteiro e a qualquer subsistema mensurável, o que a torna uma verificação de consistência para qualquer modelo de filas calculado. Se um cálculo produz $L$ e $W$ que violam $L = \lambda W$, pelo menos um cálculo ou uma conversão de unidades está errado.

## Algoritmo e exemplo resolvido

Para usar a lei de Little, identifique a região (sistema ou fila), determine se o tempo dado é o tempo de permanência $W$ ou a espera na fila $W_q$, garanta que a taxa de chegada e o tempo estejam em unidades compatíveis e aplique a identidade adequada. As formas rearranjadas são $W = L/\lambda$, $L_q = \lambda W_q$ e $W_q = L_q/\lambda$.

Exemplo resolvido. Uma sala de espera de uma clínica, modelada como uma fila estacionária, tem taxa de chegada $\lambda = 18$ clientes por hora, e cada cliente passa, em média, $W = 25$ minutos no sistema. Converta o tempo de permanência para horas: $25/60$ hora. A lei de Little fornece
$$L = 18 \times \frac{25}{60} = 7{,}50 \text{ clientes em média no sistema}.$$

Se, em vez disso, o sistema tem taxa de chegada de 24 por hora e número médio de clientes no sistema $L = 10$, o tempo médio no sistema é
$$W = \frac{10}{24} \text{ horas} = \frac{10}{24} \times 60 = 25{,}00 \text{ minutos}.$$

Para a fila isoladamente, suponha que as chegadas sejam de 30 por hora e que os clientes esperem na fila, em média, $W_q = 6$ minutos. Então
$$L_q = 30 \times \frac{6}{60} = 3{,}00 \text{ clientes esperando}.$$

## Contraexemplo

A lei de Little falha se o sistema é instável e o número de clientes no sistema cresce indefinidamente. Em uma fila $M/M/1$ com taxa de chegada $\lambda = 10$ e taxa de atendimento $\mu = 8$, a intensidade de tráfego é maior que um, a fila cresce linearmente com o tempo e nem $L$ nem $W$ têm limite estacionário finito. Aplicar $L = \lambda W$ com um $W$ finito calculado a partir de um instantâneo transitório não teria sentido.

Uma segunda falha é misturar regiões. Aplicar a fórmula do sistema $L = \lambda W$ usando o tempo de espera na fila $W_q$ em vez do tempo de permanência $W$ omite o tempo de atendimento e subestima $L$. A relação conecta $L_q$ com $W_q$ e $L$ com $W$, e não pares cruzados.

## Erros comuns

Os estudantes frequentemente esquecem de converter minutos em horas ou horas em minutos quando $\lambda$ é expressa por hora. A análise dimensional detecta isso: $\lambda$ tem clientes por hora, então $W$ deve estar em horas para produzir clientes.

Outro erro é supor que a lei de Little exige distribuições exponenciais. Ela é livre de distribuição e vale para qualquer sistema de filas estacionário com médias de longo prazo bem definidas. Um terceiro erro é aplicar $L = \lambda W$ a um lote de horizonte finito com perfil transitório conhecido, em que os efeitos de fronteira não são desprezíveis; a identidade de longo prazo exige que os limites existam.

## Conceitos relacionados

A notação de Kendall classifica as filas cujo desempenho a lei de Little relaciona. A lei é usada para deduzir tempos de espera a partir de comprimentos médios de fila em filas de nascimento e morte, modelos com múltiplos servidores, filas com prioridade e redes de filas, e reaparece na validação de simulações de eventos discretos.
