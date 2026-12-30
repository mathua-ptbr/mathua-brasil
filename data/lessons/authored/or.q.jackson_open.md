# Redes de filas de Jackson abertas

Uma rede de Jackson aberta generaliza filas em tandem para uma rede de nós onde chegadas externas entram, clientes se movem entre nós de acordo com probabilidades de roteamento e eventualmente saem. Sob hipóteses markovianas, a distribuição estacionária do vetor conjunto de comprimentos de fila tem forma de produto, de modo que cada nó se comporta como uma fila $M/M/c$ independente com taxa de chegada igual ao seu tráfego total. As equações de tráfego determinam essas taxas de chegada totais a partir das chegadas externas e das probabilidades de roteamento.

## Definição e notação

Sejam os nós $i = 1, \dots, m$. As chegadas externas ao nó $i$ formam um processo de Poisson de taxa $r_i \ge 0$. Um cliente que sai do nó $j$ é roteado para o nó $i$ com probabilidade $p_{ji}$, deixa a rede com probabilidade $1 - \sum_i p_{ji}$ e todas as escolhas de roteamento são independentes dos estados das filas. O nó $i$ tem $c_i$ servidores exponenciais idênticos com taxa por servidor $\mu_i$. As equações de tráfego para as taxas de chegada totais $\lambda_i$ são
$$\lambda_i = r_i + \sum_{j=1}^{m} \lambda_j p_{ji}, \qquad i = 1,\dots,m.$$
A estabilidade exige $\lambda_i < c_i \mu_i$ em cada nó, com utilização $\rho_i = \lambda_i/(c_i\mu_i)$. A distribuição conjunta estacionária tem forma de produto:
$$P(n_1,\dots,n_m) = \prod_{i=1}^{m} P_i(n_i),$$
onde $P_i(n_i)$ é a distribuição estacionária de uma fila $M/M/c_i$ isolada com taxa de chegada $\lambda_i$ e taxa de serviço $\mu_i$. Para nós com um único servidor, isso dá $P_i(0) = 1-\rho_i$ e, em particular, a probabilidade de todos os nós estarem vazios é $\prod_i (1-\rho_i)$.

## Hipóteses e dedução

As redes de Jackson abertas assumem chegadas externas de Poisson, tempos de serviço exponenciais em cada servidor, decisões de roteamento independentes com probabilidades fixas, buffers ilimitados e ausência de roteamento ou bloqueio dependentes do estado. A rede é aberta porque clientes podem sair e clientes externos podem entrar, de modo que o número total na rede não tem restrição de conservação. A estabilidade exige que o tráfego efetivo em cada nó esteja abaixo de sua capacidade de serviço.

A dedução da equação de tráfego é o balanço de fluxo ao longo do tempo. As chegadas ao nó $i$ vêm do fluxo externo $r_i$ mais as saídas de cada nó $j$ roteadas para $i$. Na estacionariedade, a taxa de saída do nó $j$ é igual à sua taxa de chegada $\lambda_j$, porque cada cliente eventualmente deixa o nó. Assim, a taxa de fluxo total que entra em $i$ é $r_i + \sum_j \lambda_j p_{ji}$ e a estacionariedade iguala isso a $\lambda_i$. Na forma matricial, $\lambda = r + \lambda P$, onde $P$ é a matriz de roteamento; se o raio espectral de $P$ for menor que um, $(I-P^T)\lambda = r$ tem uma única solução não negativa.

O teorema de Jackson prova a forma de produto substituindo o candidato de forma de produto nas equações de balanço global da cadeia de Markov em tempo contínuo. As transições que aumentam ou diminuem o comprimento da fila de um nó se combinam com os termos de roteamento dos outros nós. As probabilidades de roteamento se incorporam às taxas de chegada efetivas que satisfazem as equações de tráfego, fazendo com que as equações de balanço se separem nó a nó exatamente como no caso de filas de nascimento e morte independentes. Uma vez que a forma de produto vale, as marginais dos nós são distribuições $M/M/c_i$ e os comprimentos de fila em nós distintos são independentes em um instante fixo. O número total esperado na rede é $\sum_i L_i$ e a probabilidade de um caminho de nós estar vazio se fatora entre os nós.

## Algoritmo e exemplo resolvido

Resolva as equações de tráfego para todos os $\lambda_i$, verifique $\lambda_i < c_i\mu_i$, calcule a utilização de cada nó e a distribuição estacionária $M/M/c_i$ isolada, depois multiplique as probabilidades entre os nós para eventos conjuntos e some as médias para os totais esperados. Para uma rede alimentada adiante, em que o roteamento vai apenas do nó 1 para o nó 2, as equações se resolvem sequencialmente; para ciclos, resolva um sistema linear.

Exemplo resolvido. Uma rede aberta tem dois nós. As chegadas externas são $r_1 = 10$ por hora no nó 1 e $r_2 = 4$ por hora no nó 2. Uma fração $p = 25$ por cento das saídas do nó 1 é roteada para o nó 2. Então $\lambda_1 = r_1 = 10$ e a equação de tráfego para o nó 2 dá
$$\lambda_2 = r_2 + 0,25 \lambda_1 = 4 + 0,25 \times 10 = 6,50 \text{ por hora}.$$
Se o nó 2 tem taxa de serviço $\mu_2 = 13$ por hora, sua utilização é $\rho_2 = 6,5/13 = 0,50$.

Para uma rede de dois nós com nós de um único servidor, suponha que o nó 1 tenha taxa de chegada 4 e taxa de serviço 8 e que o nó 2 tenha taxa de chegada 6 e taxa de serviço 10. Então $\rho_1 = 0,5$ e $\rho_2 = 0,6$, de modo que a probabilidade estacionária de ambos os nós estarem vazios é
$$P(0,0) = (1-0,5)(1-0,6) = 0,5 \times 0,4 = 0,20.$$

## Contraexemplo

Uma rede fechada não tem chegadas externas e tem uma população fixa de clientes $N$, de modo que suas equações de tráfego diferem por uma constante de normalização e os comprimentos de fila não são independentes. Aplicar a fórmula de forma de produto aberta $\prod(1-\rho_i)$ a uma rede fechada ignora a restrição de população fixa e a constante de normalização sobre os estados com $\sum n_i = N$. A equação de tráfego aberta com $r_i = 0$ tem apenas a solução trivial $\lambda = 0$ quando o roteamento é conservativo, confirmando que a vazão em uma rede fechada é determinada pela população de clientes e não por taxas externas.

Um segundo contraexemplo é uma rede com bloqueio ou buffers finitos. Se o nó 2 está cheio, o nó 1 não pode transferir clientes, o que acopla os comprimentos de fila e viola as hipóteses de roteamento independente e buffer ilimitado. A forma de produto deixa de valer e as equações de tráfego de Jackson abertas superestimam a vazão porque ignoram o bloqueio.

## Erros comuns

Os estudantes frequentemente transpõem a matriz de roteamento na equação de tráfego ou usam a taxa externa $r_i$ como taxa de chegada total. A taxa total inclui todo o fluxo interno roteado dos outros nós, de modo que um nó com chegadas externas nulas ainda pode ter $\lambda_i$ positivo.

Um erro frequente é multiplicar probabilidades de eventos dos nós sem verificar que a forma de produto se aplica, ou assumir que as saídas de um nó são independentes de seu estado de fila em todos os instantes. A independência na forma de produto de Jackson diz respeito aos comprimentos de fila conjuntos estacionários, não a uma independência temporal arbitrária. Os estudantes também esquecem de verificar a estabilidade em cada nó, e não apenas a utilização total da rede.

## Conceitos relacionados

As redes de Jackson abertas generalizam o teorema de Burke e as filas em tandem para topologias de roteamento arbitrárias. Elas se apoiam no balanço de fluxo de tráfego, em marginais markovianas de nascimento e morte e em distribuições estacionárias de forma de produto. Redes fechadas exigem a análise de Gordon-Newell, enquanto redes não markovianas ou com bloqueio precisam de aproximação ou simulação de eventos discretos.
