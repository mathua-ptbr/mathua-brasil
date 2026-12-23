# O teorema binomial

O teorema binomial expande uma potência de uma soma contando quantas vezes cada termo pode ser escolhido. Ele transforma uma multiplicação longa em uma fórmula.

## Contando os termos

Em \((x+a)^n\), cada termo tem a forma \(\binom{n}{k}x^k a^{n-k}\). O coeficiente binomial conta as maneiras de escolher \(k\) fatores de \(x\) entre \(n\) fatores.

Há \(n+1\) termos, e os coeficientes são simétricos porque \(\binom{n}{k}=\binom{n}{n-k}\).

## O termo constante e a soma

O termo constante é o termo em \(x^0\), então ele é igual a \(a^n\). Nada depende dos outros coeficientes.

Fazer \(x=1\) torna cada termo igual a um coeficiente, então a soma de todos os coeficientes é \((1+a)^n\).

## Lendo um coeficiente

Para encontrar o coeficiente de \(x^k\), use \(\binom{n}{k}a^{n-k}\). Calcule primeiro o coeficiente binomial e depois multiplique pela potência de \(a\).

Um erro comum é usar \(a^k\) em vez de \(a^{n-k}\). Os expoentes em cada termo devem somar \(n\).

Para uma potência pequena como \((x+2)^4\), escrever os cinco termos e verificar que os coeficientes são 1, 8, 24, 32 e 16 dá confiança na fórmula.
