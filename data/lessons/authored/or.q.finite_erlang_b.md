# Sistemas M/M/c/K com buffer finito e sistemas de perda Erlang B

Filas com buffer finito limitam o número de clientes permitidos no sistema, de modo que chegadas que encontram o buffer cheio são bloqueadas ou perdidas. A fórmula de Erlang B descreve um sistema de perda com $c$ servidores e sem sala de espera, que é o modelo clássico de troncalização telefônica. De modo mais geral, uma fila de nascimento e morte $M/M/c/K$ trunca a distribuição estacionária na capacidade $K$, alterando a normalização e tornando a probabilidade de bloqueio uma medida de desempenho central.

## Definição e notação

Uma fila $M/M/c/K$ tem chegadas de Poisson com taxa $\lambda$, serviço exponencial com taxa $\mu$ por servidor, $c$ servidores e capacidade total de $K$ clientes, incluindo os que estão em atendimento, com $1 \le K \le \infty$. As taxas de nascimento são $\lambda_n = \lambda$ para $0 \le n < K$ e zero em $n = K$; as taxas de morte são $\mu_n = n\mu$ para $1 \le n \le c$ e $c\mu$ para $c < n \le K$. A carga oferecida é $a = \lambda/\mu$.

Quando $K = c$, não há sala de espera e o sistema é um sistema de perda $M/M/c/c$. A probabilidade de bloqueio estacionária é a de Erlang B:
$$B(c,a) = \frac{a^c/c!}{\sum_{n=0}^{c} a^n/n!}.$$

Para o caso especial $M/M/1/K$ com $c=1$ e $\rho = \lambda/\mu \ne 1$, truncar a distribuição geométrica em $K$ dá
$$P_K = \frac{(1-\rho)\rho^K}{1-\rho^{K+1}}.$$
A vazão efetiva aceita é $\lambda_{\text{eff}} = \lambda(1 - P_K)$, pois as chegadas bloqueadas não entram no sistema.

## Hipóteses e dedução

O modelo de perda assume chegadas de Poisson, serviços exponenciais, servidores idênticos, limite de capacidade $K$, sem espera além da capacidade e clientes bloqueados que saem sem tentar novamente. Para $M/M/1/K$, a cadeia de nascimento e morte de servidor único tem espaço de estados finito $0,\dots,K$ e não exige $\lambda < \mu$ para uma distribuição estacionária, pois a capacidade limita a fila. Erlang B assume um sistema de perda puro com $K = c$ e sem fila.

Para $M/M/c/c$, resolver o balanço de nascimento e morte dá $P_n = P_0 a^n/n!$ para $0 \le n \le c$, pois a taxa de morte é $n\mu$ até $c$. A normalização exige $P_0 = 1/\sum_{n=0}^c a^n/n!$ e a probabilidade de bloqueio é a probabilidade de o sistema estar no estado $c$:
$$P_c = P_0 \frac{a^c}{c!} = \frac{a^c/c!}{\sum_{n=0}^c a^n/n!}.$$
Esta é a fórmula de Erlang B. Diferentemente de Erlang C, não há cauda geométrica, pois o estado $c$ é absorvente contra chegadas adicionais.

Para $M/M/1/K$, o balanço dá $P_n = \rho^n P_0$ para $n = 0,\dots,K$. A normalização fornece
$$P_0 = \frac{1-\rho}{1-\rho^{K+1}}, \qquad P_K = P_0 \rho^K = \frac{(1-\rho)\rho^K}{1-\rho^{K+1}}.$$
Quando $\rho = 1$, todos os $K+1$ estados são igualmente prováveis e $P_K = 1/(K+1)$ por normalização direta. A vazão é a taxa de chegada vezes a probabilidade de não ser bloqueado, $\lambda_{\text{eff}} = \lambda(1-P_K)$, e a taxa de saídas concluídas é igual à vazão no estado estacionário.

## Algoritmo e exemplo resolvido

Para Erlang B, calcule $a$ se forem dados $\lambda$ e $\mu$, depois some $a^n/n!$ de $n=0$ até $c$ e divida o último termo pela soma. Para $M/M/1/K$, calcule $\rho = \lambda/\mu$, avalie $P_K$ usando a forma fechada e então multiplique $\lambda$ por $1-P_K$ para obter a vazão.

Exemplo resolvido. Um sistema de perda tem carga oferecida $a = 4$ erlangs e $c = 3$ servidores. Calcule os termos $a^n/n!$: 1, 4, 8 e $4^3/6 = 64/6 \approx 10{,}6667$. A soma é $1 + 4 + 8 + 10{,}6667 = 23{,}6667$. A probabilidade de bloqueio de Erlang B é
$$B(3,4) = \frac{10{,}6667}{23{,}6667} \approx 0{,}4507.$$

Para uma fila $M/M/1/4$ com buffer finito, taxa de serviço $\mu = 20$ e taxa de chegada $\lambda = 15$ clientes por hora, $\rho = 0{,}75$ e $K = 4$. Então
$$P_4 = \frac{(1-0{,}75)0{,}75^4}{1-0{,}75^5} = \frac{0{,}25 \times 0{,}3164}{1 - 0{,}2373} = \frac{0{,}0791}{0{,}7627} \approx 0{,}1037.$$
A vazão efetiva é $\lambda(1-P_4) = 15 \times (1 - 0{,}1037) \approx 13{,}44$ clientes por hora.

## Contraexemplo

Aplicar a fórmula de Erlang C para $M/M/c$ com buffer infinito a um sistema de perda $M/M/c/c$ superestima a espera e dá um comprimento de fila positivo mesmo que não exista fila. Em um grupo de troncos com capacidade $c=c$, as chegadas que encontram todos os servidores ocupados são bloqueadas e nunca esperam. O espaço de estados termina em $c$, então uma cauda geométrica além de $c$ não deve ser incluída.

Uma segunda falha é supor que $M/M/1/K$ exige $\rho < 1$ para estabilidade. Como o espaço de estados é finito, existe distribuição estacionária para todo $\rho > 0$ finito. Em $\rho = 1{,}5$ e $K = 3$, a distribuição geométrica truncada ainda se normaliza; a fila simplesmente passa a maior parte do tempo próxima da capacidade e bloqueia chegadas. No entanto, fórmulas que usam $1-\rho^{K+1}$ devem tratar $\rho = 1$ separadamente para evitar divisão por zero.

## Erros comuns

Os estudantes frequentemente confundem Erlang B com Erlang C. Erlang B é a probabilidade de bloqueio em um sistema de perda sem sala de espera e usa soma até $n=c$; Erlang C é a probabilidade de espera em uma fila com sala de espera ilimitada e inclui o fator de cauda $1/(1-\rho)$.

Outro erro usa $\rho$ em vez da carga oferecida $a$ em Erlang B. Com $c$ servidores, os termos fatoriais envolvem $a = \lambda/\mu$, enquanto $\rho = a/c$ é a utilização por servidor. Em fórmulas com buffer finito, os estudantes às vezes calculam a vazão como $\lambda$ em vez de $\lambda(1-P_K)$, esquecendo que os clientes bloqueados nunca entram.

## Conceitos relacionados

Os sistemas de perda Erlang B são o limite de capacidade finita das filas $M/M/c$ e se conectam a Erlang C ao mudar se as chegadas bloqueadas entram na fila ou partem. As cadeias de nascimento e morte com buffer finito generalizam-se para $M/M/c/K$ com sala de espera, e os cálculos de vazão alimentam a análise de bloqueio em redes de filas e a simulação de eventos discretos.
