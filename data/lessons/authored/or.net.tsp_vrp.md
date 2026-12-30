# Formulações do problema do caixeiro-viajante e do roteamento de veículos

O problema do caixeiro-viajante busca o passeio fechado mais curto que visita cada cidade exatamente uma vez, enquanto o problema de roteamento de veículos o generaliza para uma frota de veículos com capacidade que atende clientes a partir de um depósito. Ambos os modelos são combinatórios e NP-difíceis, de modo que suas formulações de programação inteira dependem de desigualdades estruturais, como cortes de eliminação de subciclos e limites de capacidade. Suas relaxações orientam algoritmos de branch-and-bound e de planos de corte.

## Definição e notação

Para o problema do caixeiro-viajante simétrico em um conjunto de $n$ cidades com distâncias simétricas $c_{ij} = c_{ji} \ge 0$, variáveis binárias $x_{ij} \in \{0,1\}$ indicam se a aresta $\{i,j\}$ é usada no passeio. A formulação com restrições de grau exige que cada cidade tenha grau dois:
$$\sum_{j \ne i} x_{ij} = 2 \quad \text{para cada cidade } i,$$
e deve ser completada com restrições de eliminação de subciclos. Para todo subconjunto próprio não vazio $S \subset V$ com $2 \le |S| \le n-2$, a restrição de corte
$$\sum_{i \in S, j \notin S} x_{ij} \ge 2$$
força o passeio a sair e reentrar em $S$. Os subconjuntos complementares $S$ e $V \setminus S$ definem o mesmo corte.

No roteamento de veículos, é dado um depósito 0 juntamente com clientes $1,\dots,n$, cada um com demanda $q_i$, e veículos de capacidade $Q$. Uma rota é um ciclo depósito-passeio-depósito que atende um subconjunto de clientes cuja demanda total é no máximo $Q$. Cada cliente deve ser visitado exatamente uma vez ao longo de todas as rotas.

## Hipóteses e dedução

As formulações do PCV assumem uma matriz de custos completa métrica ou, ao menos, que satisfaça a desigualdade triangular quando se usam aproximações padrão, embora as formulações de programação inteira aceitem quaisquer custos. O PCV simétrico identifica um passeio com seu reverso, de modo que o número de passeios distintos, a menos de reversão e cidade inicial, é $(n-1)!/2$ para $n \ge 3$. Fixar uma cidade inicial elimina a simetria rotacional e, em seguida, identificar as travessias revertidas reduz a contagem pela metade.

Quanto à contagem das desigualdades de subciclos, há $2^n$ subconjuntos de $V$. O conjunto vazio e o conjunto completo não definem cortes próprios. Os conjuntos unitários e os co-unitários ($n-1$ elementos) se refeririam a uma aresta, não a um subciclo não trivial, e são excluídos na contagem não trivial padrão. Isso deixa os subconjuntos de tamanhos de 2 a $n-2$, cujo número é
$$2^n - 1 - n - n - 1 = 2^n - 2 - 2n.$$
Identificar cada subconjunto com seu complemento emparelha esses cortes, de modo que o número de desigualdades distintas de eliminação de subciclos não triviais é
$$\frac{2^n - 2 - 2n}{2} = 2^{n-1} - n - 1.$$
Para $n = 4$, restam apenas subconjuntos de tamanho 2, o que dá 3 desigualdades de corte distintas.

Para a capacidade no PRV, a demanda total de todos os clientes é $\sum_i q_i$. Como cada veículo carrega no máximo $Q$, qualquer roteamento exige pelo menos
$$k_{\min} = \left\lceil \frac{\sum_i q_i}{Q} \right\rceil$$
veículos. Esse limite é necessário, mas nem sempre suficiente, pois restrições geográficas e de duração das rotas podem exigir mais veículos.

## Algoritmo e exemplo resolvido

Instâncias pequenas do PCV podem ser resolvidas por programação dinâmica sobre subconjuntos em tempo $O(n^2 2^n)$ ou por branch-and-bound com planos de corte de eliminação de subciclos. Para o PRV, a geração de colunas ou o branch-and-price gera rotas viáveis como colunas e resolve um problema mestre de partição de conjuntos. Heurísticas como vizinho mais próximo, economia e busca local fornecem limites superiores, enquanto as relaxações de PL fornecem limites inferiores.

Exemplo resolvido. Para um PCV simétrico em $n = 5$ cidades, o número de desigualdades distintas de eliminação de subciclos não triviais é
$$2^{5-1} - 5 - 1 = 16 - 6 = 10.$$
Estas correspondem aos $\binom{5}{2} = 10$ cortes com um lado de duas cidades.

Para uma instância de PRV com três demandas de clientes 6, 7 e 5 e capacidade de veículo $Q = 8$, a demanda total é $6 + 7 + 5 = 18$, de modo que o limite inferior de veículos pela capacidade é
$$\left\lceil \frac{18}{8} \right\rceil = 3.$$
Nenhum par dessas demandas cabe junto, pois $6 + 5 = 11 > 8$, então cada veículo atende um cliente e 3 veículos são de fato necessários.

Para uma instância de roteamento com $n = 12$ clientes e um primeiro veículo que deve receber um subconjunto não ordenado de $k = 3$ clientes, o número de subconjuntos candidatos é
$$\binom{12}{3} = 220.$$

## Contraexemplo

As restrições de grau, por si sós, não definem um passeio do PCV. Em seis cidades, uma solução viável para as equações de grau pode ser dois ciclos disjuntos de três cidades, cada cidade com grau dois, mas a solução é desconexa e não é um único passeio. Os cortes de eliminação de subciclos são necessários para proibir tais coberturas de ciclos desconexas.

Um segundo contraexemplo é supor que o limite inferior de capacidade para o PRV é sempre atingível. Se três clientes demandam 4 unidades cada, com capacidade 8, e as localizações estão em três ramos muito separados, dois clientes poderiam caber pela capacidade, mas podem violar um limite de tempo de deslocamento não capturado pelo limite puro de demanda. Mesmo considerando apenas a capacidade de demanda, demandas indivisíveis de clientes podem tornar o limite do teto frouxo; para demandas 5,5,5 e $Q = 6$, $\lceil 15/6 \rceil = 3$ é justo, mas para demandas 4,4,4,4 e $Q = 7$, o teto é 3, enquanto cada rota pode carregar no máximo um cliente, de modo que 4 veículos são necessários.

## Erros comuns

Os estudantes frequentemente contam todos os $n!$ ordenamentos de $n$ cidades como passeios distintos, esquecendo a simetria de rotação e reversão. Quando a simetria é ignorada, fixar uma cidade inicial dá $(n-1)!$ passeios orientados, enquanto os passeios simétricos não orientados somam $(n-1)!/2$.

Um erro comum de formulação é omitir as restrições de eliminação de subciclos e aceitar uma cobertura de ciclos desconexa. No PRV, os estudantes às vezes usam a demanda média em vez da demanda total para estimar o tamanho da frota ou esquecem que uma demanda de cliente maior que a capacidade do veículo torna a instância inviável.

## Conceitos relacionados

O PCV é um caso especial do roteamento de veículos com um único veículo sem capacidade e se conecta a relaxações de designação e a planos de corte de subciclos. O PRV baseia-se no PCV mais a lógica de localização de instalações e de empacotamento em caixas (bin-packing) para capacidade. Ambos dependem de teoria dos grafos, programação inteira e métodos de geração de rotas.
