# Fluxo multicommodity e relaxações de PL

O fluxo multicommodity encaminha várias commodities distintas por uma única rede compartilhada, acoplando-as apenas por meio das capacidades compartilhadas dos arcos. Cada commodity tem suas próprias equações de conservação e demanda, de modo que o modelo mantém uma variável de fluxo por commodity e por arco. As linhas de capacidade compartilhada quebram a total unimodularidade que o fluxo de uma única commodity possui, tornando as relaxações fracionárias de PL e as lacunas de integralidade fracas características centrais da teoria.

## Definição e notação

Seja $K$ um conjunto finito de commodities. Cada commodity $k \in K$ tem uma origem $s_k$, um destino $t_k$ e uma demanda $d_k \ge 0$. As variáveis $x_{ij}^k \ge 0$ dão o fluxo da commodity $k$ no arco $(i,j) \in A$. O arco $(i,j)$ tem capacidade $u_{ij} \ge 0$ compartilhada por todas as commodities e custos unitários $c_{ij}^k$ específicos de cada commodity. O programa linear de fluxo multicommodity é
$$\min \sum_{k \in K} \sum_{(i,j) \in A} c_{ij}^k x_{ij}^k$$
sujeito à conservação de fluxo de cada commodity em cada nó, às restrições de capacidade compartilhada
$$\sum_{k \in K} x_{ij}^k \le u_{ij} \quad \text{para todo arco } (i,j)$$
e às cotas $x_{ij}^k \ge 0$. A relaxação de PL abandona qualquer exigência de que uma commodity use um único caminho não dividido.

## Hipóteses e dedução

O modelo de PL padrão supõe que o fluxo pode se dividir fracionariamente e que as capacidades dos arcos são aditivas entre as commodities. Se as commodities não podem compartilhar capacidade, a restrição compartilhada é omitida e o problema se decompõe em fluxos de custo mínimo de uma única commodity separados, um por commodity. Com capacidade compartilhada, a matriz é em blocos diagonais nas linhas de commodity, mas acoplada por linhas de capacidade cujo padrão de entradas não é uma matriz de incidência de rede.

Para ver por que a integralidade pode falhar, considere um nó com dois arcos de entrada de commodities e um arco de saída compartilhado. A linha de capacidade contém múltiplas variáveis de blocos de commodities diferentes. Uma submatriz pequena pode ter determinante maior que um, de modo que as soluções básicas podem ser fracionárias. Ainda assim, a PL permanece uma relaxação convexa válida: todo fluxo multicommodity viável inteiro é viável para a PL, de modo que o valor ótimo da PL é uma cota inferior para o fluxo ótimo não dividido ou inteiro.

Uma cota de capacidade simples decorre diretamente da restrição compartilhada. Se duas commodities com demandas $d_1$ e $d_2$ precisam ambas atravessar um único arco compartilhado de capacidade $C$, o fluxo total por esse arco não pode exceder $\min(d_1 + d_2, C)$. Essa cota vale para qualquer relaxação viável, pois nenhuma commodity pode exceder sua demanda e o arco não pode exceder sua capacidade.

## Algoritmo e exemplo resolvido

Para um número pequeno de commodities, a geração de colunas ou uma formulação de PL baseada em caminhos escreve uma variável por caminho candidato. O problema mestre seleciona fluxos de caminho sujeitos às igualdades de demanda e às capacidades compartilhadas dos arcos. O problema de precificação encontra um caminho de custo reduzido negativo para cada commodity usando caminhos mais curtos com comprimentos de arco iguais a $c_{ij}^k$ mais os preços duais das capacidades. A decomposição de Dantzig-Wolfe e a relaxação lagrangiana desacoplam as commodities atribuindo preços temporários às capacidades compartilhadas.

Exemplo resolvido. Duas commodities têm demandas $d_1 = 14$ e $d_2 = 11$ unidades e ambas precisam atravessar um arco compartilhado de capacidade $C = 20$. As demandas independentes somam 25, o que excede a capacidade 20. Na relaxação de PL, o fluxo total máximo através do arco compartilhado é
$$\min(14 + 11, 20) = 20 \text{ unidades}.$$
No balanço do nó, suponha que uma commodity chega com 18 unidades, recebe 9 unidades de oferta do nó e retira 7 unidades de demanda local. Seu fluxo de saída necessário é $18 + 9 - 7 = 20$ unidades. Um roteamento de duas commodities de 9 unidades da commodity 1 a um custo de 4 por unidade e 6 unidades da commodity 2 a um custo de 7 por unidade tem custo variável total
$$9 \times 4 + 6 \times 7 = 36 + 42 = 78.$$

## Contraexemplo

Resolver cada commodity separadamente e depois somar as rotas ignora as linhas de capacidade compartilhada. Com duas commodities, cada uma demandando 8 unidades através de um arco compartilhado de capacidade 10, cada fluxo de custo mínimo independente pode encaminhar 8 unidades por esse arco, sugerindo um fluxo combinado de 16. O roteamento combinado é inviável porque $16 > 10$, de modo que o roteamento separado por caminhos mais curtos não é uma solução multicommodity viável.

Um segundo contraexemplo à integralidade é a perda da total unimodularidade assim que duas commodities compartilham um arco. Um ótimo fracionário de PL pode dividir uma unidade de fluxo entre dois caminhos mesmo quando toda demanda e toda capacidade são inteiras. Arredondar cada commodity independentemente pode então violar a capacidade compartilhada ou deixar de atender a uma demanda.

## Erros comuns

Um erro comum é usar uma única variável de fluxo compartilhada $x_{ij}$ para todas as commodities. Isso perde a identidade da commodity, torna impossível a conservação por commodity e transforma o modelo de volta em um fluxo de uma única commodity.

Outro erro é supor que a relaxação de PL multicommodity é sempre inteira porque cada bloco de commodity se parece com uma matriz de rede. As linhas de capacidade de acoplamento destroem a total unimodularidade. Os estudantes também confundem os sinais de oferta e demanda nos nós e atribuem a mesma variável de custo a todas as commodities mesmo quando os custos diferem por commodity.

## Conceitos relacionados

O fluxo multicommodity generaliza o fluxo de rede de custo mínimo e motiva a decomposição lagrangiana e a geração de colunas. O projeto de redes com custo fixo adiciona variáveis binárias de abertura de arco sobre o acoplamento multicommodity, e métodos de planos de corte são usados para fortalecer as relaxações de PL resultantes.
