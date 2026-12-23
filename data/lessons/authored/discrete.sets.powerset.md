# Conjuntos das partes e contagem de subconjuntos

O **conjunto das partes** de \(A\), escrito \(\mathcal{P}(A)\), é o conjunto de todos os subconjuntos de \(A\). Um conjunto com \(n\) elementos tem \(2^n\) subconjuntos, porque cada elemento está independentemente dentro ou fora, e as \(n\) escolhas independentes dão \(2^n\) resultados.

## O conjunto das partes

Para \(A = \{1,2,3\}\) o conjunto das partes tem oito membros: o conjunto vazio, os três conjuntos unitários, os três pares e o próprio \(A\). O conjunto vazio e \(A\) são sempre membros, e é por isso que a contagem começa em dois, e não em um.

O conjunto das partes é um conjunto cujos elementos são conjuntos, e esse é o primeiro lugar em que a distinção entre ser membro e ser subconjunto importa: \(\{1\}\) é um elemento de \(\mathcal{P}(A)\), enquanto 1 é um elemento de \(A\).

## Contagem de subconjuntos

Um subconjunto de tamanho \(k\) é uma escolha de \(k\) elementos entre \(n\), então o número de subconjuntos com \(k\) elementos é \(\binom{n}{k}\). Somando em todos os \(k\) recuperamos o total: \(\sum_k \binom{n}{k} = 2^n\), que é o teorema binomial em \(x = y = 1\).

Para um conjunto com seis elementos, o número de subconjuntos com dois elementos é \(\binom{6}{2} = 15\). O total de 64 se decompõe em \(1 + 6 + 15 + 20 + 15 + 6 + 1\) conforme o tamanho do subconjunto.

## Escolher qual lado contar

Algumas questões ficam mais fáceis contando o complemento. O número de subconjuntos de um conjunto de \(n\) elementos que **evitam** um elemento fixo \(a\) é \(2^{n-1}\), já que os elementos restantes ficam livres; o número dos que **contêm** \(a\) é o mesmo, pois a escolha de \(a\) é forçada e o restante fica livre.

Assim, "subconjuntos que contêm \(a\)" e "subconjuntos que evitam \(a\)" são ambos \(2^{n-1}\), e as duas contagens dividem os \(2^n\) subconjuntos em metades iguais. Reconhecer qual lado de uma restrição tem a contagem menor é o mesmo movimento de contar pelo complemento, um nível acima.
