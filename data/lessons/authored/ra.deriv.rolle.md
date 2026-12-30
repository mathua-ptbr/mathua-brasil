# Teorema de Rolle

O teorema de Rolle garante uma tangente horizontal entre dois pontos de mesma altura. É o motor por trás do teorema do valor médio.

## Extremos iguais

Seja \(f\) contínua em \([a,b]\) e derivável no interior, com \(f(a) = f(b)\). Então algum \(c\) em \((a,b)\) tem \(f'(c) = 0\). A função \(f(t) = t^2 - 4t + 3\) tem \(f(0) = f(4) = 3\), e \(f'(t) = 2t - 4\) se anula em \(c = 2\).

## O ponto crítico interior

A demonstração toma um máximo ou um mínimo no interior. Se \(f\) é constante, a derivada se anula em todos os pontos. Caso contrário, algum ponto interior é extremante, e a derivada ali é zero porque os quocientes de diferenças dos dois lados têm sinais opostos.

## Demonstração do teorema do valor médio

Subtraia a corda: \(g(t) = f(t) - f(a) - \frac{f(b)-f(a)}{b-a}(t-a)\). Então \(g(a) = g(b) = 0\), logo \(g'(c) = 0\) para algum \(c\), o que dá \(f'(c) = \frac{f(b)-f(a)}{b-a}\). Para \(f(t) = t^3\) em \([0,2]\) o coeficiente angular é 4, e o ponto é \(c = \sqrt{4/3} \approx 1,155\).

O teorema de Rolle é o teorema do valor médio com a corda achatada, e toda aplicação do teorema do valor médio passa por ele.
