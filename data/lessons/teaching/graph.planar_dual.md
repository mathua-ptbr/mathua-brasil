# Grafos Planares Duais

## Faces e a Fórmula de Euler

Um desenho planar divide o plano em faces, incluindo a face externa ilimitada. A fórmula de Euler para um grafo planar conexo diz que V - E + F = 2. Reorganizando, obtém-se F = E - V + 2, que é a maneira mais rápida de contar faces uma vez que o desenho está fixado.

A fórmula pressupõe que o grafo é conexo e que o desenho não tem cruzamentos desnecessários. Para grafos desconexos, a contagem muda conforme o número de componentes, de modo que o caso conexo é o utilizado na maioria dos exercícios.

## Construindo o Dual

O grafo dual coloca um vértice dentro de cada face do desenho original e liga dois vértices duais sempre que as faces correspondentes compartilham uma aresta. Pontes tornam-se laços no dual, porque a mesma face está em ambos os lados de uma ponte.

O dual depende do desenho, não apenas do grafo abstrato, embora desenhos planares diferentes do mesmo grafo conexo produzam duais relacionados por isomorfismo planar. O número de vértices duais é sempre igual ao número de faces.

## Contagens de Arestas do Dual

Cada aresta do grafo original corresponde a uma aresta do dual, de modo que os dois grafos têm o mesmo número de arestas. O dual do dual retorna o grafo planar conexo original. Esses dois fatos permitem alternar as contagens sem redesenhar.

Contagens de faces, contagens de vértices duais e contagens de arestas duais são, portanto, três visões do mesmo cálculo pela fórmula de Euler. Verificar uma contra a outra é uma maneira útil de detectar deslizes aritméticos em um cálculo manual.
