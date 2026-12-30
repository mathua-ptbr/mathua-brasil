# Desigualdade de Cheeger

A desigualdade de Cheeger relaciona a expansão de arestas de um grafo ao segundo autovalor do seu laplaciano normalizado.

## Expansão de arestas

A constante de Cheeger \(h(G)\) é o mínimo de \(|\partial S|/|S|\) sobre conjuntos \(S\) com no máximo metade dos vértices. Ela mede a maneira mais barata de separar uma pequena parte.

## A desigualdade

Para o laplaciano normalizado, \(\frac{1-\lambda_2}{2}\le h(G)\le\sqrt{2(1-\lambda_2)}\). Portanto, um intervalo espectral grande força uma boa expansão, e uma boa expansão força um intervalo, a menos de uma raiz quadrada.

## Exemplos

O grafo completo \(K_n\) tem \(h=n/2\) e \(\lambda_2=n/(n-1)\), de modo que a cota superior está longe de ser justa. Um caminho longo tem \(h\) pequeno e \(\lambda_2\) pequeno, e os dois lados da desigualdade são da mesma ordem.

Para verificar seu entendimento, escolha um conjunto pequeno, obtenha uma cota inferior para o intervalo e calcule o caso do grafo completo.

O intervalo espectral e o corte mais barato limitam-se mutuamente, com uma perda de raiz quadrada em uma das direções.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
