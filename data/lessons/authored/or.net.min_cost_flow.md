# Fluxo de custo mínimo em redes e unimodularidade total

Encaminhar oferta para atender à demanda com custo mínimo obriga cada nó intermediário a equilibrar o que chega com o que sai. Um modelo de fluxo de custo mínimo em redes representa isso como um programa linear sobre um grafo direcionado cuja matriz de restrições tem uma linha por nó e uma coluna por arco. A estrutura especial dessa matriz de incidência nó-arco torna a matriz de restrições totalmente unimodular, de modo que todo vértice do politopo viável é inteiro sempre que ofertas, demandas e capacidades forem inteiras.

## Definição e notação

Seja $G = (V, A)$ um grafo direcionado finito com capacidades de arco $u_{ij} \ge 0$ e custos unitários $c_{ij} \in \mathbb{R}$ para cada arco $(i,j) \in A$. Cada nó $v \in V$ tem uma oferta $b_v \in \mathbb{Z}$; $b_v$ positivo significa que o nó produz fluxo e $b_v$ negativo significa que ele consome fluxo, com $\sum_{v \in V} b_v = 0$. Um fluxo viável é um vetor $x \in \mathbb{R}^{|A|}$ que satisfaz a conservação de fluxo
$$\sum_{(i,j) \in A} x_{ij} - \sum_{(j,i) \in A} x_{ji} = b_i \quad \text{para todo } i \in V,$$
juntamente com as cotas $0 \le x_{ij} \le u_{ij}$ para cada arco. O objetivo é minimizar o custo total $\sum_{(i,j) \in A} c_{ij} x_{ij}$.

A matriz de incidência nó-arco $N$ tem linhas indexadas pelos nós e colunas indexadas pelos arcos, com entrada $+1$ na cauda e $-1$ na cabeça de cada arco. Uma matriz é totalmente unimodular quando toda submatriz quadrada tem determinante 0, 1 ou $-1$. Como cada coluna de $N$ tem exatamente um $+1$ e um $-1$, $N$ é totalmente unimodular.

## Hipóteses e dedução

A garantia de integralidade pressupõe capacidades finitas, um fluxo viável, ofertas e demandas inteiras e uma matriz de restrições de rede pura. Ela não exige custos inteiros, pois a integralidade de uma solução básica ótima depende do lado direito $b$ e da matriz de cotas, e não dos coeficientes da função objetivo.

A prova da unimodularidade total procede por indução sobre o tamanho de uma submatriz quadrada de $N$. Qualquer submatriz com uma coluna nula tem determinante zero. Caso contrário, escolha uma coluna com uma única entrada não nula; seu valor é $+1$ ou $-1$, de modo que expandir ao longo dessa coluna reduz o determinante ao determinante de uma submatriz de rede menor, a menos do sinal. Uma submatriz cujas colunas têm todas dois elementos não nulos ou contém um ciclo, caso em que as colunas são linearmente dependentes e o determinante é zero, ou pode ser reduzida após eliminar uma linha, pois cada coluna soma zero na matriz completa. Repetindo esse argumento, restam apenas 0, $+1$ ou $-1$.

Pela regra de Cramer, toda solução básica viável resolve $N_B x_B = b$. Como $N_B$ é unimodular, $x_B = N_B^{-1} b$ é um vetor inteiro quando $b$ é inteiro. Portanto, resolver a relaxação de programação linear com o método simplex ou o método simplex de rede retorna um fluxo ótimo inteiro e nenhum branch-and-bound é necessário.

## Algoritmo e exemplo resolvido

Os algoritmos de cancelamento de ciclos e simplex de rede mantêm um fluxo viável e o melhoram por meio de ciclos residuais. Construa a rede residual com capacidade residual direta $u_{ij} - x_{ij}$ ao custo $c_{ij}$ e capacidade residual reversa $x_{ij}$ ao custo $-c_{ij}$. Um ciclo residual de custo negativo reduz estritamente o custo. No simplex de rede, mantenha uma base de árvore geradora, calcule os potenciais dos nós a partir dos custos reduzidos da árvore e faça o pivô ao longo do ciclo do arco que entra quando um arco não básico tem custo reduzido negativo.

Exemplo resolvido. Dois arcos paralelos conectam a fonte $s$ ao sumidouro $t$. O arco A tem capacidade 6 e custo unitário 2, enquanto o arco B tem capacidade 8 e custo unitário 5. A oferta em $s$ é de 10 unidades. Como A é mais barato, envie 6 unidades por A e as 4 unidades restantes por B. O custo total é
$$6 \times 2 + 4 \times 5 = 12 + 20 = 32.$$
O fluxo em cada arco está dentro de suas cotas e a conservação vale em $s$ e $t$. Se os custos unitários fossem invertidos, a mesma lógica de preencher primeiro o mais barato enviaria 8 unidades pelo arco mais barato antes de usar as 2 restantes no arco caro.

## Contraexemplo

A unimodularidade total é uma propriedade da matriz de restrições, não da linguagem de rede em prosa. Suponha que um planejador adicione uma restrição lateral não relacionada $x_1 + x_2 \le 1$, em que ambas as variáveis são arcos de rede que compartilham a mesma cauda. A matriz aumentada passa a ter uma linha com dois elementos $+1$ e sua submatriz quadrada pode ter determinante 2. O programa linear resultante pode ter um vértice fracionário mesmo com dados inteiros, de modo que arredondar uma solução do programa linear deixa de ser desnecessário ou seguro. Outra falha ocorre quando faltam capacidades e um ciclo de custo negativo ilimitado leva o custo a $-\infty$.

## Erros comuns

Um erro comum é resolver um modelo multi-commodity com uma variável de fluxo por arco e supor que o teorema de integralidade de commodity única ainda se aplica. Com várias commodities, cada restrição de capacidade compartilhada acopla colunas de commodities diferentes, a matriz perde a unimodularidade total e podem surgir ótimos fracionários.

Um segundo erro é esquecer os arcos residuais reversos durante o cancelamento de ciclos. Mover fluxo ao longo de um caminho residual pode exigir cancelar fluxo anterior em um arco direto. Sem o arco reverso ao custo $-c_{ij}$, o algoritmo perde redirecionamentos mais baratos e pode parar em um fluxo subótimo. Um terceiro erro é confundir a convenção de sinal para o balanço dos nós ou para o custo reduzido $c_{uv} + \pi_u - \pi_v$.

## Conceitos relacionados

Esta aula se apoia em fluxo máximo-corte mínimo e na forma padrão de programação linear. Ela fornece a base de integralidade usada por bases de árvore geradora e pelo simplex de rede, por problemas de transporte e designação e por relaxações de fluxo multi-commodity. O projeto de redes com custo fixo adiciona variáveis binárias de abertura que deliberadamente quebram a unimodularidade total.
