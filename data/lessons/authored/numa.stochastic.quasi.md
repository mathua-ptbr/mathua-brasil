# Quasi-Monte Carlo

O Quasi-Monte Carlo substitui pontos aleatórios por uma sequência de baixa discrepância. Os pontos preenchem o domínio de forma mais uniforme, de modo que o erro cai mais rápido do que a taxa aleatória em dimensão baixa.

## Discrepância

A discrepância mede a maior diferença entre a fração empírica e a fração verdadeira de pontos em uma caixa. Uma sequência de baixa discrepância mantém essa diferença pequena.

## Taxa de erro

Para um integrando suave, o erro é aproximadamente \(O((\log N)^{d}/N)\), melhor do que \(N^{-1/2}\) quando d é modesto. O logaritmo acaba dominando em dimensão alta.

## Aleatorização

O scrambling restaura a ausência de viés e fornece uma estimativa de erro computável. A sequência embaralhada mantém sua baixa discrepância.

Para verificar seu entendimento, compare as contagens em uma caixa, compare com a taxa aleatória e embaralhe a sequência.

Pontos uniformemente distribuídos superam os aleatórios até que a dimensão se torne o fator dominante.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
