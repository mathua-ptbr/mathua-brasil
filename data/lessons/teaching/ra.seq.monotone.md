# Convergência Monótona

**Teorema da convergência monótona:** uma sequência crescente e limitada superiormente converge para o seu supremo, e uma sequência decrescente limitada inferiormente converge para o seu ínfimo.

## Sequências monótonas limitadas convergem

Seja uma sequência crescente que permanece abaixo de alguma cota superior. O conjunto de seus termos é não vazio e limitado superiormente, logo, pela completude, possui uma menor cota superior. Dado um épsilon positivo, algum termo está acima do supremo menos épsilon, pois, caso contrário, o supremo menos épsilon seria uma cota superior menor. A monotonicidade então mantém todo termo posterior entre aquele e o supremo, de modo que a cauda fica a menos de épsilon do limite. O mesmo argumento se aplica de forma descendente para uma sequência decrescente.

## Resolvido: uma recorrência com raiz quadrada

Considere a sequência que começa em zero e cujo cada termo é a raiz quadrada de a mais o termo anterior, em que a é positivo. Os termos crescem porque a raiz quadrada de a mais x excede x sempre que x está abaixo da raiz positiva da equação L ao quadrado igual a a mais L. Eles são limitados superiormente por essa raiz, já que a raiz quadrada permanece abaixo dela. Assim, a sequência converge, e passar ao limite na recorrência dá L ao quadrado igual a a mais L, cuja solução positiva é um mais a raiz quadrada de um mais quatro a, tudo sobre dois.

## Por que é útil

A convergência monótona fornece a existência sem uma fórmula explícita para o limite. É a maneira padrão de definir constantes como e como o limite de somas crescentes e limitadas, e de definir a soma de uma série de termos não negativos como o supremo de suas somas parciais. Também está na base dos testes da comparação e da integral para séries, em que a limitação e a monotonicidade das somas parciais são exatamente o que se verifica. Existência primeiro, valor depois, é o padrão.
