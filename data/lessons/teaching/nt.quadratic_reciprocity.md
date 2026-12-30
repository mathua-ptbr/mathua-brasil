# Reciprocidade Quadrática

**Lei da reciprocidade quadrática:** Para primos ímpares distintos \(p\) e \(q\), os símbolos \((p/q)\) e \((q/p)\) coincidem, a menos que ambos os primos sejam 3 mod 4, caso em que eles discordam. O produto é \((-1)^{((p-1)/2)((q-1)/2)}\).

## Resolvido: 5 e 7 coincidem

Como 5 é 1 mod 4, o sinal é positivo e \((5/7) = (7/5)\):
1. Reduza: 7 é 2 mod 5, então \((7/5) = (2/5)\).
2. 2 é um não resíduo módulo 5 (os quadrados são apenas 1 e 4), então \((2/5) = -1\).
3. Portanto \((5/7) = -1\) sem precisar buscar módulo 7.

Assim, a reciprocidade troca uma questão módulo 7 por uma questão módulo 5, e depois conclui por inspeção.

## Resolvido: 3 e 11 discordam

Tanto 3 quanto 11 são 3 mod 4, então o sinal é negativo: \((3/11) = -(11/3)\):
1. Reduza: 11 é 2 mod 3, então \((11/3) = (2/3)\).
2. Os quadrados módulo 3 são apenas 1, então \((2/3) = -1\).
3. Portanto \((3/11) = 1\): de fato, \(5^2 = 25\), e \(25 - 3 = 22\) é múltiplo de 11.

Assim, o sinal de menos inverte a resposta: \((3/11) = 1\) enquanto \((11/3) = -1\).

## Resolvido: calculando 3 sobre 5 rapidamente

Calcule \((3/5)\) de duas maneiras e compare:
1. Diretamente: os resíduos módulo 5 são 1 e 4, e o 3 está faltando, então \((3/5) = -1\).
2. Por reciprocidade: 5 é 1 mod 4, então \((3/5) = (5/3) = (2/3) = -1\).
3. Ambos os caminhos coincidem em -1.

Assim, a reciprocidade é um atalho, não uma regra nova: casos pequenos se verificam à mão.
