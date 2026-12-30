# O núcleo de calor em um grafo

O núcleo de calor difunde uma função sobre os vértices, e seu limite para tempos longos é a distribuição de graus.

## A equação

A equação do calor em um grafo é \(\frac{d}{dt}f=-Lf\), com solução \(f(t)=e^{-Lt}f(0)\). A exponencial de matriz é definida por meio dos autovalores do laplaciano.

## Forma espectral

Escrevendo \(L=\sum_i \lambda_i u_i u_i^{T}\), obtém-se \(e^{-Lt}=\sum_i e^{-\lambda_i t}u_i u_i^{T}\). O autovalor nulo sobrevive para sempre, e cada um dos demais modos decai à sua própria taxa.

## O limite

Quando \(t\to\infty\), a solução se aproxima da projeção sobre o vetor constante, que, para um grafo conexo, é a distribuição de graus dividida por \(2m\). O calor total é conservado ao longo de todo o processo.

Para verificar sua compreensão, escreva a equação do calor, expanda em autovetores e faça o tempo tender ao infinito.

A difusão suaviza uma função até que reste apenas o modo estacionário, e o espectro determina a taxa.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas é o método que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
