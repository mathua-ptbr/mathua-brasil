# O Método de Gauss-Seidel

**Método de Gauss-Seidel:** como o de Jacobi, mas cada valor atualizado é usado imediatamente nas equações seguintes, o que costuma convergir mais rápido.

## Usando valores novos de imediato

Gauss-Seidel percorre as incógnitas em ordem e, assim que um novo valor é calculado, usa-o nas equações que vêm depois na mesma varredura. A informação, portanto, percorre a malha dentro de uma única varredura, em vez de esperar pela próxima. Essa pequena mudança de contabilidade costuma reduzir aproximadamente à metade o número de iterações.

## Resolvido: a segunda incógnita

Ao calcular a segunda incógnita, Gauss-Seidel usa o novo valor da primeira incógnita obtido na mesma varredura, em vez do valor antigo. Isso torna a estimativa da segunda equação um pouco mais próxima da solução, e o efeito se acumula ao longo da varredura. O resultado é a mesma solução convergida do método de Jacobi, alcançada mais cedo.

## Sua garantia e sua forma matricial

Assim como o de Jacobi, Gauss-Seidel tem convergência garantida quando a matriz é estritamente diagonal dominante. Ele pode ser escrito como uma decomposição em que a matriz de iteração envolve o triângulo inferior da matriz, pois as entradas já atualizadas são a parte triangular inferior. A sobre-relaxação sucessiva generaliza o método ao extrapolar com um parâmetro de sobre-relaxação.
