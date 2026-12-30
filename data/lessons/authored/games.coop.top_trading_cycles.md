# Alocação de casas e ciclos de troca principais

Os ciclos de troca principais (TTC, do inglês *top trading cycles*) alocam casas indivisíveis entre agentes que cada um possui uma casa e têm preferências estritas sobre todas as casas. Cada agente aponta para uma casa remanescente favorita e cada casa aponta para seu proprietário, produzindo um grafo direcionado com pelo menos um ciclo. Os ciclos são executados simultaneamente e removidos, e o procedimento se repete até que toda casa seja alocada. O TTC é à prova de estratégia, Pareto eficiente e seleciona o núcleo.

## Ciclos de troca e rodadas do algoritmo

Em cada rodada do TTC, cada agente remanescente aponta para a casa remanescente mais preferida e cada casa remanescente aponta para seu proprietário. Como cada nó tem grau de saída um em um grafo direcionado finito, existe pelo menos um ciclo direcionado. Cada agente em um ciclo recebe a casa para a qual aponta, e todos os agentes e casas nos ciclos são removidos. Se um mercado começa com $n$ agentes e o primeiro ciclo contém $k$ agentes, então
$$n-k$$
agentes permanecem para a próxima rodada. Por exemplo, com $n=12$ agentes e um primeiro ciclo de comprimento 4, restam 8 agentes.

## Contagem de atribuições de casas

Um problema de alocação de casas com $m$ casas e $n$ agentes, em que cada agente deve receber uma casa distinta, tem
$$P(m,n)=m(m-1)\cdots(m-n+1)$$
atribuições possíveis. Por exemplo, com $m=7$ casas e $n=3$ agentes, a contagem é $7\cdot6\cdot5=210$. Quando $m=n$, o número de bijeções é $n!$. O resultado do TTC é uma atribuição particular determinada pelas preferências, mas o número total de atribuições viáveis depende apenas dos tamanhos dos conjuntos.

## Listas de preferências e escolhas ordenadas

Se um participante em um mercado de alocação de casas ordena $k$ casas distintas entre $m$ casas disponíveis, o número de listas ordenadas possíveis é
$$P(m,k)=\frac{m!}{(m-k)!}.$$
Por exemplo, com $m=6$ casas e uma lista de $k=3$ casas distintas, há $6\cdot5\cdot4=120$ listas ordenadas possíveis. O TTC exige que cada agente ordene as casas remanescentes, então o tamanho da lista de preferências faz parte da representação de entrada. Preferências estritas tornam a escolha principal única em cada nó.

## Definição

Um problema de alocação de casas com proprietários existentes consiste em um conjunto de agentes $N$, um conjunto de casas $H$ com $|N|=|H|$, uma atribuição inicial de propriedade que designa uma casa a cada agente e uma ordem de preferência estrita $\succ_i$ sobre $H$ para cada agente $i$. Os ciclos de troca principais procedem em rodadas: cada agente remanescente aponta para sua casa remanescente mais preferida, cada casa remanescente aponta para seu proprietário, os ciclos são executados atribuindo a cada agente em um ciclo a casa para a qual ele aponta, e os membros do ciclo e suas casas saem do mercado. O algoritmo termina quando todos os agentes receberam uma casa.

## Dedução

Em cada rodada, o grafo direcionado sobre os agentes e casas remanescentes dá a cada nó grau de saída um, em que um agente aponta para uma casa e uma casa aponta para seu proprietário. Um grafo funcional finito contém um ciclo direcionado: comece em qualquer nó e siga os ponteiros; como o conjunto de nós é finito, algum nó se repete, e o segmento repetido é um ciclo. Todo ciclo alterna agentes e casas, então executá-lo atribui casas distintas aos agentes do ciclo e remove números iguais de agentes e casas. Assim, se $n$ agentes estão presentes inicialmente e o primeiro ciclo tem comprimento $k$, a próxima rodada tem $n-k$ agentes. A contagem de atribuições e listas ordenadas usa o princípio multiplicativo: a primeira posição tem $m$ escolhas, a segunda $m-1$ e assim por diante para $k$ posições, dando $P(m,k)$.

## Exemplo resolvido

Três agentes 1, 2, 3 possuem as casas $A, B, C$, respectivamente, com preferências $1:B\succ A\succ C$, $2:C\succ B\succ A$ e $3:A\succ C\succ B$. O agente 1 aponta para $B$, que aponta para seu proprietário 2; o agente 2 aponta para $C$, que aponta para o proprietário 3; o agente 3 aponta para $A$, que aponta para o proprietário 1. Todos os três formam um único ciclo $1\to B\to2\to C\to3\to A\to1$, então o ciclo é executado imediatamente: o agente 1 recebe $B$, o agente 2 recebe $C$ e o agente 3 recebe $A$. Após remover o ciclo de comprimento 3, restam $3-3=0$ agentes. O mercado tem $3!=6$ atribuições possíveis e nenhuma rodada posterior.

## Contraexemplo

O TTC não é o mesmo que a ditadura serial e pode falhar em ser Pareto eficiente se os agentes forem impedidos de trocar ciclos. Suponha que os agentes sejam designados por uma ordem fixa em que o primeiro agente escolhe sua casa favorita e os agentes posteriores escolhem entre as casas restantes. Essa regra serial pode deixar um ciclo de trocas mutuamente benéficas não explorado, enquanto o TTC executa todos os ciclos simultaneamente. Além disso, o TTC exige preferências estritas; com indiferença, a escolha principal não precisa ser única e a construção do ciclo requer uma regra de desempate.

### Erro comum

Os estudantes às vezes removem apenas um agente de um ciclo ou esquecem de atualizar a propriedade das casas após os ciclos serem removidos. Todo agente e casa em cada ciclo é removido simultaneamente, e as casas remanescentes mantêm seus proprietários remanescentes para a próxima rodada.

## Conceitos relacionados

Esta aula se baseia em Emparelhamento bilateral e aceitação diferida de Gale-Shapley.
