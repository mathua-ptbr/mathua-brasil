# Testando um campo para um potencial

## O teste das derivadas parciais cruzadas

Um campo é conservativo exatamente quando é o gradiente de uma função e, em uma região simplesmente conexa, isso acontece exatamente quando

\[\frac{\partial Q}{\partial x} = \frac{\partial P}{\partial y}.\]

O teste é um cálculo sobre as duas componentes e, para \(\mathbf{F} = (2x + 3y,\ 4x + 5y)\), ele dá 4 contra 3, então o campo não é conservativo e não existe potencial.

## Encontrando o potencial

Quando o teste passa, integre qualquer uma das componentes para recuperar o potencial. Para \((2x,\ 2y)\), as derivadas parciais cruzadas são ambas zero, então integrar \(P\) em \(x\) dá \(x^2 + g(y)\), e derivar isso em \(y\) e comparar com \(Q\) dá \(g'(y) = 2y\). O potencial é \(x^2 + y^2 + C\).

A constante importa para a integral, mas não para uma diferença de potenciais, que é tudo o que uma integral de linha pede.

## Quando o teste não é suficiente

O teste diz respeito a uma região simplesmente conexa. O campo \((-y, x)/(x^2 + y^2)\) passa nele em todos os pontos, exceto na origem, e sua integral ao longo de um círculo centrado ali não é zero, então não existe um único potencial no plano perfurado. A falha está no domínio, não no cálculo.
