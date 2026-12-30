# A iteração de Arnoldi

A iteração de Arnoldi generaliza o método de Lanczos para matrizes não simétricas. Ela constrói uma base ortonormal e uma matriz de Hessenberg superior cujos autovalores aproximam os do operador.

## Gram-Schmidt

Cada novo vetor é ortogonalizado em relação a todos os vetores da base anteriores, de modo que a recorrência é longa em vez de de três termos. Na prática, usa-se o Gram-Schmidt modificado por questões de estabilidade.

## A matriz de Hessenberg

A matriz projetada é de Hessenberg superior, com coeficientes obtidos da ortogonalização. Ela é pequena sempre que o número de passos é pequeno.

## Custo

O passo \(k\) custa um produto matriz-vetor e cerca de \(2kn\) operações para a ortogonalização, de modo que o total é \(O(k^{2}n)\).

Para verificar seu entendimento, ortogonalize o novo vetor, leia a projeção e conte os produtos.

Arnoldi projeta um problema não simétrico grande sobre um problema de Hessenberg pequeno.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, refaça-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
