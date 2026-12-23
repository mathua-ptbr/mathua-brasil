# Subespaços de Krylov

O subespaço de Krylov de ordem k é gerado pelas primeiras k imagens de um vetor sob uma matriz. Os métodos de Krylov buscam soluções aproximadas dentro dele.

## Definição

O subespaço é gerado por v, Av, A ao quadrado v e assim por diante até A elevado a k menos um v. Sua dimensão é no máximo k e pode ser menor quando aparece um subespaço invariante.

## Encaixe

Cada subespaço de Krylov contém o anterior. As dimensões aumentam até que a sequência se torne dependente, o que ocorre no grau do polinômio minimal de v.

## Métodos

Gradientes conjugados, GMRES e Arnoldi constroem bases desses subespaços. Eles diferem no produto interno e na condição de otimalidade que impõem.

Para verificar sua compreensão, liste as imagens, encaixe os subespaços e construa uma base.

Os subespaços de Krylov são os espaços de busca naturais para métodos iterativos sem matriz.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
