# O método das potências

**Método das potências:** multiplicar repetidamente um vetor pela matriz e normalizar, de modo que o vetor cresce em direção ao autovetor dominante e o fator de crescimento se aproxima do autovalor dominante.

## Deixando a direção dominante vencer

A maioria dos vetores pode ser escrita como uma combinação dos autovetores da matriz. Cada multiplicação pela matriz estica cada componente pelo seu autovalor, então, após muitas multiplicações, a componente com o maior autovalor domina as demais. Normalizar após cada passo mantém os números sob controle enquanto a direção se estabiliza.

## Exemplo resolvido: uma matriz simétrica

Para a matriz simétrica com entradas diagonais dois e dois e entrada fora da diagonal um, os autovalores são três e um. Após passos suficientes, a iterada se alinha com o autovetor do autovalor três, e a razão entre valores normalizados sucessivos se aproxima de três. O método das potências, portanto, retorna o autovalor dominante, três.

## Taxa, limites e variantes

O método converge a uma taxa determinada pela razão entre o segundo maior autovalor e o maior, de modo que é lento quando eles estão próximos. Ele exige que o autovalor dominante seja único em valor absoluto, ou a iteração oscilará entre direções concorrentes. O método das potências inverso usa a inversa da matriz para encontrar o autovalor mais próximo de um deslocamento escolhido.
