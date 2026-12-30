# Coloração fracionária

A coloração fracionária permite que as cores sejam compartilhadas, e o ótimo resultante fica entre o número de clique e o número cromático.

## A relaxação

Atribua um peso não negativo a cada conjunto independente, de modo que todo vértice receba peso total pelo menos um. O número cromático fracionário é o peso total mínimo, escrito \(\chi_f(G)\).

## Limites

Todo grafo satisfaz \(\omega(G)\le\chi_f(G)\le\chi(G)\). Para um grafo vértice-transitivo, \(\chi_f(G)=n/\alpha(G)\), a ordem dividida pelo número de independência.

## Valores

O grafo completo \(K_n\) tem \(\chi_f=n\). Um grafo bipartido com pelo menos uma aresta tem \(\chi_f=2\), e o ciclo \(C_5\) tem \(\chi_f=5/2\). O último valor é fracionário, embora todo número cromático seja um número inteiro.

Para verificar sua compreensão, atribua pesos aos conjuntos independentes, compare com o número de clique e calcule um grafo completo.

Compartilhar cores entre conjuntos independentes dá origem a um programa linear cujo ótimo pode ser fracionário.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem das operações, não uma aproximação.
