# Redes de filas fechadas e análise de valor médio

Uma rede de filas fechada mantém uma população fixa de clientes circulando entre nós, sem chegadas ou partidas externas. Como o total de clientes é conservado, os comprimentos das filas estão correlacionados e as equações de tráfego de forma produto do modelo aberto não se aplicam diretamente. A forma produto de Gordon-Newell ainda vale para redes fechadas markovianas, e a análise de valor médio calcula medidas de desempenho médias para populações pequenas de clientes de forma iterativa, sem avaliar a constante de normalização completa.

## Definição e notação

Considere uma rede fechada com $m$ nós e uma população fixa de clientes $N \ge 1$. Cada nó $i$ é um servidor único com tempo de serviço exponencial de média $s_i$ (a demanda de serviço por visita) e probabilidades de roteamento $p_{ij}$ irredutíveis e conservativas, $\sum_j p_{ij} = 1$. Cada cliente tem uma razão de visitas $e_i$ ao nó $i$ satisfazendo $e_i = \sum_j e_j p_{ji}$, normalizada de modo que a vazão total seja $X$ e a vazão no nó $i$ seja $X_i = e_i X$. A distribuição estacionária de forma produto de Gordon-Newell sobre os estados $n$ com $\sum_i n_i = N$ é
$$P(n) = \frac{1}{G(N)} \prod_{i=1}^{m} \frac{(e_i s_i)^{n_i}}{n_i!},$$
em que $G(N)$ é a constante de normalização somando sobre todos os estados com população $N$.

Para dois nós de servidor único com tempos de serviço $s_1$ e $s_2$, a análise de valor médio (MVA) inicializa $Q_i(0) = 0$ e itera para $n = 1, \dots, N$:
$$R_i(n) = s_i(1 + Q_i(n-1)), \qquad X(n) = \frac{n}{\sum_{i=1}^{m} R_i(n)}, \qquad Q_i(n) = X(n) R_i(n).$$
Aqui $X(n)$ é a vazão do sistema, $R_i(n)$ é o tempo médio de resposta no nó $i$ com $n$ clientes e $Q_i(n)$ é o número médio no nó $i$. Quando $N \to \infty$, a vazão se aproxima do limite do gargalo $X_{\max} = 1/\max_i s_i$.

## Hipóteses e dedução

O modelo de rede fechada assume uma população fixa $N$, serviço exponencial markoviano em nós de servidor único, probabilidades de roteamento fixas independentes do estado e ausência de bloqueio ou prioridades. A forma produto de Gordon-Newell exige que a cadeia de roteamento seja irredutível e conservativa, de modo que todo cliente continue circulando. As demandas de serviço $s_i$ podem ser pensadas como o tempo total de serviço por visita dividido pela frequência de visitas, o que dá centros de serviço com carga independente.

A recursão da MVA vem da lei de Little aplicada ao nó $i$ com população $n$. Um cliente que chega ao nó $i$ encontra o servidor ocupado com probabilidade igual ao número médio no nó $i$ com $n-1$ clientes, por causa do teorema da chegada para redes fechadas. Se o nó tem $Q_i(n-1)$ clientes em média, pela lei de Little a fração de tempo em que está ocupado é $X_i(n-1)s_i = Q_i(n-1)$ para um servidor único, então o tempo de resposta no nó $i$ com $n$ clientes é $s_i(1 + Q_i(n-1))$. O tempo de resposta total entre os nós é $\sum_i R_i(n)$; a vazão conduz $n$ clientes por esse ciclo, então a lei de Little para o sistema inteiro dá $X(n) = n/\sum_i R_i(n)$. Em seguida, os comprimentos de fila dos nós seguem de $Q_i(n) = X_i(n) R_i(n)$ com $X_i = X$ para razão de visitas igual a um.

O limite de vazão do gargalo decorre de que nenhum nó pode processar mais de um cliente por tempo de serviço $s_i$, então a vazão da rede não pode exceder $1/s_i$ para qualquer nó $i$. Reciprocamente, à medida que a população cresce, todos os nós acabam permanecendo ocupados e a vazão se aproxima do inverso do maior tempo de serviço.

## Algoritmo e exemplo resolvido

Para a MVA, inicialize as filas em zero. Para cada nível de população $n = 1, \dots, N$, calcule o tempo de resposta de cada nó $R_i(n) = s_i(1+Q_i(n-1))$, some as respostas, calcule a vazão $X(n) = n/\sum_i R_i(n)$ e atualize $Q_i(n)=X(n)R_i(n)$. A iteração final dá o desempenho na população $N$. Para a análise de gargalo, calcule $X_{\max}=1/\max_i s_i$.

Exemplo resolvido. Uma rede fechada tem $N = 3$ clientes e dois nós de servidor único com tempos de serviço $s_1 = 1$ minuto e $s_2 = 3$ minutos. Iteração $n=1$: $R_1(1)=1$, $R_2(1)=3$, $X(1)=1/4=0,25$, $Q_1(1)=0,25$, $Q_2(1)=0,75$. Iteração $n=2$: $R_1(2)=1(1+0,25)=1,25$, $R_2(2)=3(1+0,75)=5,25$, $X(2)=2/6,5 \approx 0,3077$, $Q_1(2)=0,3846$, $Q_2(2)=1,6154$. Iteração $n=3$: $R_1(3)=1(1+0,3846)=1,3846$, $R_2(3)=3(1+1,6154)=7,8462$, $X(3)=3/9,2308 \approx 0,3250$ clientes por minuto e $Q_1(3)=0,3250 \times 1,3846 \approx 0,45$ clientes.

Para uma rede de três nós com tempos de serviço $s_1 = 2$, $s_2 = 5$ e $s_3 = 10$ minutos, o gargalo é o nó 3, com tempo de serviço 10, então a vazão assintótica máxima é $1/10 = 0,1000$ clientes por minuto.

## Contraexemplo

Aplicar as equações de tráfego de Jackson abertas com chegadas externas nulas produz apenas a solução de vazão nula, o que é errado para uma rede fechada com $N > 0$. Uma rede fechada tem população fixa de clientes, então a vazão é determinada pela constante de normalização e pelo tempo de serviço do gargalo, não por taxas de chegada externas. Ignorar a conservação e tratar os nós como filas abertas independentes perde o acoplamento de que os comprimentos totais das filas somam $N$.

Uma segunda falha é usar o limite do gargalo como vazão exata para $N$ finito. Com $N = 1$, uma rede de dois nós com tempos de serviço 1 e 3 tem vazão $1/(1+3) = 0,25$, não $1/3 \approx 0,333$, porque o único cliente passa tempo nos dois nós. O limite do gargalo só é aproximado à medida que a população cresce, não é atingido para $N$ pequeno.

## Erros comuns

Os estudantes frequentemente executam a MVA usando as filas da iteração atual $Q_i(n)$ em vez das da iteração anterior $Q_i(n-1)$ ao calcular $R_i(n)$. O teorema da chegada exige a rede com um cliente a menos em regime estacionário, então a defasagem é essencial.

Outro erro é esquecer que $X(n)$ é igual à vazão em cada nó de servidor único apenas quando as razões de visitas são iguais ou normalizadas a um. Com probabilidades de roteamento que enviam clientes ao nó 1 com mais frequência do que ao nó 2, as vazões dos nós diferem e as demandas de serviço devem incorporar as razões de visitas. Os estudantes também confundem o número médio em um nó com o número total na rede; a soma $\sum_i Q_i(N)$ deve ser igual a $N$ na convergência.

## Conceitos relacionados

As redes de filas fechadas estendem a forma produto de Jackson a populações conservadas e usam a análise de valor médio como alternativa eficiente à avaliação das constantes de normalização. Elas se apoiam na lei de Little e no raciocínio de gargalo e modelam sistemas como células de manufatura, vazão de lotes em computadores e planejamento de capacidade em saúde com um número fixo de tarefas.
