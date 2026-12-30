# Teorema dos Números Primos

**Teorema dos números primos (TNP):** Com \(\pi(x)\) contando os primos até \(x\), a razão entre \(\pi(x)\) e \(x/\log x\) tende a 1 conforme \(x\) cresce. Equivalentemente, o \(n\)-ésimo primo fica próximo de \(n \log n\), e um inteiro aleatório próximo de \(x\) é primo com probabilidade de cerca de \(1/\log x\).

## Resolvido: estimando pi de 100

Compare a estimativa de uma linha com a contagem verdadeira:
1. \(\log 100\) é aproximadamente 4,6, então \(100/\log 100\) é aproximadamente 21,7.
2. A contagem real é 25: há 25 primos até 100.
3. A estimativa já fica dentro de 4 do valor verdadeiro, e o erro relativo diminui conforme \(x\) cresce.

Assim, \(x/\log x\) acompanha \(\pi(x)\): uma estimativa de uma linha com precisão honesta.

## Resolvido: densidade perto de um milhão

Aplique a forma de densidade \(1/\log x\) em \(x = 10^6\):
1. \(\log 10^6\) é aproximadamente 13,8.
2. Então cerca de 1 em cada 14 inteiros perto de um milhão é primo.
3. Equivalentemente, um bloco de 140 inteiros consecutivos ali contém cerca de 10 primos.

Assim, o teorema prevê a frequência local, não apenas os totais globais: a primalidade rareia de forma logarítmica.

## Resolvido: a heurística do n-ésimo primo

Inverta a estimativa para conjecturar o \(n\)-ésimo primo via \(p_n \approx n \log n\):
1. Para \(n = 1000\): \(\log 1000\) é aproximadamente 6,9, então a conjectura é cerca de 6900.
2. O verdadeiro 1000º primo é 7919.
3. A conjectura fica abaixo por cerca de 13 por cento, precisão típica de primeira ordem.

Assim, a mesma lei se lê ao contrário: as contagens fornecem os tamanhos, e os tamanhos fornecem as contagens.
