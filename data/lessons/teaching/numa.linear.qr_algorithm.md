# O Algoritmo QR

## A Iteração Básica

O algoritmo QR fatora repetidamente uma matriz em um fator ortogonal e um fator triangular superior. Em seguida, multiplica os fatores na ordem inversa.

Cada passo preserva os autovalores porque a nova matriz é ortogonalmente semelhante à antiga. Sob condições brandas, as entradas fora da diagonal diminuem e a matriz se aproxima da forma triangular.

As entradas da diagonal da matriz triangular limite são os autovalores. Para uma matriz simétrica, o limite é diagonal, e os fatores ortogonais acumulam os autovetores.

## Deslocamentos

Um deslocamento subtrai um escalar da diagonal antes da fatoração e o adiciona de volta depois. Um bom deslocamento acelera bastante o desaparecimento das entradas subdiagonais.

O deslocamento de Rayleigh usa a entrada do canto inferior direito. O deslocamento de Wilkinson escolhe o autovalor do bloco dois por dois final que está mais próximo dessa entrada.

A deflação é aplicada assim que uma entrada subdiagonal se torna desprezível. O problema então se divide em blocos menores, e o trabalho diminui a cada etapa.

## Leitura dos Autovalores

Para uma matriz triangular superior, os autovalores são simplesmente as entradas da diagonal. O algoritmo QR conduz uma matriz geral em direção a essa forma por meio de semelhança ortogonal.

Uma matriz real pode ter autovalores complexos, que aparecem como blocos dois por dois na forma de Schur real. Esses blocos são resolvidos como equações do 2º grau em vez de serem forçados a se tornar diagonais.

O algoritmo é o solucionador de autovalores denso padrão porque é estável reversamente e seu custo é cúbico no tamanho da matriz. A redução preliminar à forma de Hessenberg torna cada passo QR muito mais barato.
