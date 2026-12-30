# Teorema de Burke e filas exponenciais em tandem

O teorema de Burke afirma que, em uma fila $M/M/1$ ou $M/M/c$ estável com chegadas de Poisson, o processo de saída também é de Poisson com a mesma taxa das chegadas. Além disso, o número de clientes na fila no instante $t$ é independente dos instantes de saída anteriores a $t$. Essa notável propriedade de saída significa que uma cadeia em tandem de filas exponenciais se comporta como se cada estágio recebesse um fluxo de Poisson independente, de modo que as medidas de desempenho dos estágios se somam.

## Definição e notação

Considere um tandem de duas filas exponenciais de servidor único em série. As chegadas externas entram na primeira fila como um processo de Poisson de taxa $\lambda$. O estágio 1 tem taxa de atendimento $\mu_1$ e o estágio 2 tem taxa de atendimento $\mu_2$, com $\lambda < \min(\mu_1,\mu_2)$ para que ambos os estágios sejam estáveis. As saídas do estágio 1 tornam-se chegadas ao estágio 2.

Pelo teorema de Burke, o processo de saída do estágio 1 é de Poisson com taxa $\lambda$ e independente do estado da fila em qualquer instante fixo. Portanto, o estágio 2 é uma fila $M/M/1$ com taxa de chegada $\lambda$ e taxa de atendimento $\mu_2$. Sua probabilidade de estar vazia é $P_{0,2} = 1 - \rho_2$ com $\rho_2 = \lambda/\mu_2$. O número total esperado nas duas filas é
$$L_{\text{tot}} = \frac{\rho_1}{1-\rho_1} + \frac{\rho_2}{1-\rho_2}, \qquad \rho_i = \frac{\lambda}{\mu_i},$$
e o tempo médio total de permanência é
$$W_{\text{tot}} = \frac{1}{\mu_1-\lambda} + \frac{1}{\mu_2-\lambda}.$$

## Hipóteses e dedução

O teorema de Burke pressupõe que cada fila tenha chegadas de Poisson, tempos de atendimento exponenciais independentes, sala de espera ilimitada, um único servidor (ou vários servidores idênticos) e estabilidade $\rho < 1$. O teorema se aplica ao processo estacionário; durante um período transitório de inicialização, as saídas ainda não formam um processo de Poisson. A independência entre o processo de saída e o estado da fila vale para um instante fixo e é o que permite decompor os estágios em tandem.

A demonstração usa a reversibilidade da cadeia de nascimento e morte para $M/M/1$. Na estacionariedade, o processo de comprimento da fila é uma cadeia de Markov reversível, de modo que, se o processo for revertido no tempo, ele terá a mesma lei de transição da cadeia direta. As chegadas diretas são de Poisson com taxa $\lambda$ e, sob reversão temporal, os eventos de saída diretos tornam-se chegadas do processo revertido, que são, portanto, de Poisson com taxa $\lambda$. A reversão temporal também mostra que as saídas até o instante $t$ são independentes do estado no instante $t$. Para $M/M/c$, o mesmo argumento se aplica à cadeia de nascimento e morte com taxas $\lambda$ e $\min(n,c)\mu$.

Como o estágio 2 recebe um fluxo de Poisson com taxa $\lambda$ independente de seu próprio processo de atendimento, ele é exatamente uma fila $M/M/1$. Seu número médio de clientes no sistema e tempo de permanência são as fórmulas padrão de $M/M/1$. Os comprimentos das filas nos dois estágios são, na verdade, independentes no equilíbrio estacionário para um tandem $M/M/1$ com buffers infinitos, de modo que as esperanças e probabilidades se fatoram. O comprimento total do sistema é a soma dos comprimentos individuais e o tempo médio total de permanência é a soma dos tempos de permanência dos estágios. Mesmo sem independência, a linearidade da esperança bastaria para as médias.

## Algoritmo e exemplo resolvido

Verifique a estabilidade em cada estágio, $\lambda < \mu_i$. Trate cada estágio como uma fila $M/M/1$ independente com taxa de chegada $\lambda$ e sua própria taxa de atendimento $\mu_i$. Calcule a utilização de cada estágio $\rho_i$, a probabilidade de estar vazia $1-\rho_i$, o número médio de clientes no sistema $\rho_i/(1-\rho_i)$ e o tempo médio de permanência $1/(\mu_i-\lambda)$. Some os comprimentos para obter o total de clientes no sistema e some os tempos para obter o tempo total de permanência; se as taxas forem por hora, converta o tempo para minutos multiplicando por 60.

Exemplo resolvido. Chegadas externas entram em um tandem de dois estágios a $\lambda = 6$ clientes por hora. As taxas de atendimento dos estágios são $\mu_1 = 10$ e $\mu_2 = 12$ por hora. Ambos os estágios são estáveis porque $6 < 10$ e $6 < 12$. As utilizações são $\rho_1 = 6/10 = 0,60$ e $\rho_2 = 6/12 = 0,50$. A probabilidade de a segunda fila estar vazia é
$$P_{0,2} = 1 - 0,50 = 0,50.$$
O número total esperado nas duas filas é
$$L_{\text{tot}} = \frac{0,60}{0,40} + \frac{0,50}{0,50} = 1,50 + 1,00 = 2,50 \text{ clientes}.$$
O tempo médio total no sistema é
$$W_{\text{tot}} = \frac{1}{10-6} + \frac{1}{12-6} = \frac{1}{4} + \frac{1}{6} = \frac{5}{12} \text{ horas} = 25,00 \text{ minutos}.$$

## Contraexemplo

Se os tempos de atendimento no primeiro estágio não forem exponenciais, o processo de saída não precisa ser de Poisson. Considere um primeiro estágio $M/D/1$ com tempo de atendimento determinístico $1/\mu_1$. As saídas ocorrem em intervalos fixos após cada conclusão de atendimento, criando um processo mais regular com variabilidade menor do que as chegadas de Poisson. Alimentar esse fluxo em uma segunda fila altera seu tempo de espera em relação à hipótese $M/M/1$; isso pode reduzir a variabilidade para o estágio a jusante, mas a decomposição simples de Poisson falha.

De modo semelhante, um primeiro estágio com buffer finito bloqueia chegadas, de modo que o processo de saída não é de Poisson com taxa $\lambda$; ele é afinado pelo bloqueio e correlacionado com o estado da primeira fila. O teorema de Burke exige sala de espera infinita ou um sistema $M/M/c$ estacionário sem perdas com saídas de Poisson sob as condições do teorema.

## Erros comuns

Os estudantes frequentemente supõem que filas em tandem com distribuições gerais de atendimento podem ser analisadas como estágios $M/M/1$ independentes. O teorema de Burke é específico para sistemas markovianos exponenciais; para atendimento geral, a variabilidade das saídas é caracterizada por sua distribuição entre saídas e a superposição não é de Poisson.

Outro erro comum é somar os tempos de atendimento incorretamente ou somar os tempos de espera como inversos de somas. O tempo de permanência de cada estágio é $1/(\mu_i-\lambda)$ e o tempo total de permanência é a soma dos tempos de permanência dos estágios, não $1/(\mu_1+\mu_2-\lambda)$. Por fim, os estudantes esquecem de verificar a estabilidade em cada estágio; se um estágio tem $\mu_i \le \lambda$, todo o tandem é instável mesmo que o outro estágio seja rápido.

## Conceitos relacionados

O teorema de Burke conecta filas exponenciais em tandem às redes de Jackson abertas, nas quais as saídas de Poisson e o comportamento independente na forma de produto se generalizam para roteamento arbitrário entre nós. Ele se baseia em cadeias de nascimento e morte reversíveis e nas fórmulas de desempenho de $M/M/1$ e fornece intuição sobre por que dividir ou mesclar estágios exponenciais simplifica a análise de redes.
