# Números de Ramsey

**Número de Ramsey:** $R(a,b)$ é o menor $n$ tal que toda coloração em vermelho e azul das arestas de $K_n$ contém um $K_a$ vermelho ou um $K_b$ azul. Por simetria, $R(a,b) = R(b,a)$.

## Duas cores

Colorimos cada aresta de um grafo completo de vermelho ou azul, sem restrição quanto ao padrão. O teorema de Ramsey garante que, para $n$ suficientemente grande, um grande clique monocromático deve aparecer, independentemente de como a coloração é escolhida. O número $R(a,b)$ é o limiar exato, e é finito para todo par $a, b$. A definição conta um $K_a$ vermelho e um $K_b$ azul, de modo que os dois argumentos trocam de papel ao se trocarem as cores.

## Resolvido: R(3,3) é igual a 6

Cinco vértices não bastam: colorimos as arestas de um ciclo de 5 vértices de vermelho e o seu complemento, outro ciclo de 5 vértices, de azul, e não há triângulo monocromático. Seis vértices bastam. Escolha qualquer vértice; ele tem cinco arestas incidentes, então ao menos três compartilham uma cor, digamos vermelho, para os vizinhos $u, v, w$. Se algum par entre $u, v, w$ estiver ligado por uma aresta vermelha, essa aresta com o centro forma um triângulo vermelho. Caso contrário, todos os três pares são azuis, formando um triângulo azul. Logo, $R(3,3) = 6$.

## Valores conhecidos e crescimento

Os valores pequenos são conhecidos exatamente: $R(2,k) = k$, $R(3,4) = 9$, $R(3,5) = 14$ e $R(4,4) = 18$. O crescimento na diagonal não está resolvido: as melhores cotas conhecidas deixam uma grande lacuna entre uma potência de dois e a cota superior exponencial. Determinar $R(5,5)$ é um famoso problema em aberto, e as cotas inferiores conhecidas vêm de colorações explícitas, enquanto as cotas superiores vêm de argumentos de contagem.
