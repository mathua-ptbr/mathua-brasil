# Construção da base de Arnoldi

O processo de Arnoldi constrói uma base ortonormal de um subespaço de Krylov. Cada novo vetor é ortogonalizado em relação a todos os anteriores.

## Passo

Multiplique o último vetor da base pela matriz e, em seguida, ortogonalize-o em relação à base existente. A norma do resto fornece o próximo vetor da base.

## Hessenberg

Os coeficientes da ortogonalização formam uma matriz de Hessenberg superior. Seus autovalores aproximam os da matriz original, o que é a base dos métodos iterativos para autovalores.

## Custo

O passo k custa k produtos internos e um produto matriz-vetor. O armazenamento cresce linearmente com k, a menos que o processo seja reiniciado.

Para verificar sua compreensão, multiplique pela matriz, colete os coeficientes e conte os produtos internos.

Arnoldi é o processo de Gram-Schmidt aplicado a uma sequência de Krylov, e sua matriz de Hessenberg é a recompensa.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
