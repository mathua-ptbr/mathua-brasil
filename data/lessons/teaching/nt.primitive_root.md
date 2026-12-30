# Raízes primitivas

**Raiz primitiva:** Para um primo \(p\), a base \(g\) é primitiva quando sua ordem é \(p - 1\): suas potências \(g^0\) até \(g^{p-2}\) cobrem todos os resíduos não nulos módulo \(p\). Todo primo tem \(\varphi(p-1)\) delas.

## Resolvido: 2 é primitiva módulo 5

Liste as potências de 2 módulo 5:
1. \(2^0 = 1\), \(2^1 = 2\), \(2^2 = 4\), \(2^3 = 3\) módulo 5.
2. O conjunto 1, 2, 4, 3 é formado pelos quatro resíduos não nulos.
3. Logo a ordem é 4, que é igual a \(5 - 1\): a base 2 é primitiva módulo 5.

Assim, uma única órbita cobre todo o grupo: é isso que significa ser primitiva.

## Resolvido: 2 não é primitiva módulo 7

Mesma base, novo módulo:
1. Potências: \(2^1 = 2\), \(2^2 = 4\), \(2^3 = 1\) módulo 7, e então o ciclo se repete.
2. A órbita 2, 4, 1 tem 3 elementos, não 6.
3. Como 3 é diferente de \(7 - 1 = 6\), a base 2 não é primitiva módulo 7.

Portanto, a primitividade depende do módulo, e não apenas da base: 2 funciona módulo 5 e falha módulo 7.

## Resolvido: contando-as módulo 7

As raízes primitivas módulo 7 são exatamente os elementos de ordem 6:
1. Teste \(g = 3\): as potências são 3, 2, 6, 4, 5, 1, todas as seis distintas, logo a ordem é 6.
2. Teste \(g = 5\): as potências são 5, 4, 6, 2, 3, 1, todas as seis distintas, logo a ordem é 6.
3. Verificação da contagem: \(\varphi(7-1) = \varphi(6) = 2\), coincidindo com o par 3, 5.

Assim, a contagem \(\varphi(p-1)\) prevê e a listagem confirma: exatamente 2 raízes primitivas módulo 7.
