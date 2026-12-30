# Método de Muller

O método de Muller ajusta uma parábola por três pontos e usa uma de suas raízes como a próxima estimativa. Ele pode convergir para raízes complexas.

## Interpolação quadrática

Três pontos determinam uma parábola. O método de Muller escreve essa parábola e a resolve com a fórmula de Bhaskara.

O coeficiente líder é \((y_0+y_2-2y_1)/(2h^2)\) para pontos igualmente espaçados. Ele mede a curvatura do interpolante.

O coeficiente linear é \((y_2-y_0)/(2h)\). Juntamente com o termo constante, ele determina a parábola completamente.

## Três pontos iniciais

O método de Muller precisa de três estimativas iniciais, ao contrário do método da secante, que precisa de duas. Os três pontos definem a parábola.

O método escolhe a raiz mais próxima da iterada atual para manter o passo estável. A fórmula de Bhaskara fornece ambas as raízes.

Um triângulo de pontos mal escolhido pode tornar a parábola interpoladora quase degenerada.

## Raízes complexas

Como a parábola pode ter raízes complexas, o método de Muller pode encontrar soluções complexas de equações reais. O método de Newton com aritmética real não consegue sair da reta real.

O discriminante decide se as raízes são reais ou complexas. Um discriminante negativo significa um par conjugado complexo.

A aritmética complexa torna cada iteração mais cara, mas amplia o conjunto de raízes alcançáveis.
