# Funções de Chebyshev

**Funções de Chebyshev:** \(\theta(x) = \sum_{p \le x} \log p\) pondera cada primo pelo seu log, e \(\psi(x) = \sum_{n \le x} \Lambda(n)\) pondera potências de primos via a função de von Mangoldt \(\Lambda\). O teorema dos números primos é exatamente \(\psi(x) \sim x\).

## Resolvido: teta em 10

Some \(\log p\) sobre os primos até 10:
1. Primos: 2, 3, 5, 7, quatro termos.
2. \(\theta(10) = \log 2+\log 3+\log 5+\log 7\).
3. Numericamente, cerca de \(0{,}69+1{,}10+1{,}61+1{,}95 = 5{,}35\), abaixo de 10, já que a assíntota \(\theta(x) \sim x\) só se manifesta para \(x\) grande.

Assim, \(\theta\) transforma uma lista de primos em uma única soma ponderada: quatro primos viram um único número.

## Resolvido: von Mangoldt em 8, 9, 12

\(\Lambda(n) = \log p\) quando \(n = p^k\), e 0 caso contrário. Calcule três entradas:
1. \(8 = 2^3\): uma potência de primo, logo \(\Lambda(8) = \log 2\).
2. \(9 = 3^2\): uma potência de primo, logo \(\Lambda(9) = \log 3\).
3. \(12 = 2^2 \cdot 3\): dois primos distintos, logo \(\Lambda(12) = 0\).

Assim, \(\Lambda\) detecta potências de primos e indica o log do primo da base: \(\psi\) soma exatamente esses pesos.

## Resolvido: psi em 10

Some \(\Lambda(n)\) para \(n\) até 10:
1. Não nulo nos primos 2, 3, 5, 7, mais \(4 = 2^2\), \(8 = 2^3\) (cada um \(\log 2\)) e \(9 = 3^2\) (\(\log 3\)).
2. Total: \(\theta(10)\) mais \(2\log 2+\log 3\), cerca de 5,35 + 2,48 = 7,83.
3. Logo, \(\psi(10)\) excede \(\theta(10)\) pela cauda das potências de primos, e \(\psi(x) \sim x\) é a forma mais precisa de Chebyshev para o TNP.

Assim, \(\psi\) refina \(\theta\) com as potências de primos: mesma assíntota, erro mais justo.
