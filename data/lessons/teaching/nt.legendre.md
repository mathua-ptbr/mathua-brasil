# Símbolo de Legendre

**Símbolo de Legendre:** Para um primo ímpar \(p\) e um inteiro \(a\), o símbolo \((a/p)\) é 0 quando \(p\) divide \(a\), 1 quando \(a\) é um quadrado não nulo módulo \(p\), e -1 caso contrário. Ele comprime a pergunta "\(a\) é um quadrado módulo \(p\)" em um único valor.

## Resolvido: resíduos módulo 5

Eleve ao quadrado cada resíduo não nulo módulo 5 e ordene os resultados:
1. \(1^2 = 1\) e \(4^2 = 16 = 1\) módulo 5, logo 1 é um resíduo.
2. \(2^2 = 4\) e \(3^2 = 9 = 4\) módulo 5, logo 4 é um resíduo.
3. Nada ao quadrado dá 2 ou 3, logo ambos são não resíduos.

Assim, \((1/5) = 1\), \((4/5) = 1\) e \((2/5) = -1\): exatamente metade dos resíduos não nulos são quadrados.

## Resolvido: critério de Euler módulo 7

O critério de Euler diz que \((a/p) = 1\) exatamente quando \(a^{(p-1)/2} = 1\) módulo \(p\). Teste \(a = 2\), \(p = 7\):
1. O expoente é \((7-1)/2 = 3\).
2. \(2^3 = 8 = 1\) módulo 7, logo o critério se aplica.
3. Confirme manualmente: \(3^2 = 9 = 2\) módulo 7, logo 2 é de fato um quadrado.

Assim, uma única exponenciação substitui uma busca completa: Euler detecta a testemunha 3 sem listar todos os quadrados.

## Resolvido: o suplemento para 2

O suplemento diz que \((2/p) = 1\) exatamente quando \(p\) é 1 ou 7 módulo 8. Verifique \(p = 17\):
1. 17 módulo 8 é 1, logo o suplemento prevê \((2/17) = 1\).
2. Confirme com \(x = 6\): \(6^2 = 36\), e \(36 - 2 = 34\) é um múltiplo de 17.
3. Compare com \(p = 5\): 5 módulo 8 é 5, prevendo -1, o que coincide com \((2/5) = -1\) acima.

Assim, a classe de resíduos de \(p\) módulo 8 decide \((2/p)\) sem nenhuma busca.
