# Integrais duplas sobre um retângulo

## Iterando a integral

Uma integral sobre um retângulo é calculada como duas integrais ordinárias, uma dentro da outra:

\[\int_0^a\!\int_0^b f(x,y)\,dy\,dx.\]

A integral interna trata \(x\) como constante e produz uma função de \(x\); a externa então integra essa função no intervalo restante.

## Escolhendo a ordem

Para \(f(x, y) = x + y\) sobre \([0,a] \times [0,b]\), integrar primeiro em \(y\) dá \(bx + b^2/2\), e integrar isso em \(x\) dá \(ab(a+b)/2\). Com \(a = 4\) e \(b = 3\), o valor é \(4 \cdot 3 \cdot 7/2 = 42\).

O teorema de Fubini diz que a ordem não importa quando a função é contínua no retângulo, então a ordem é escolhida por conveniência, e não por correção. Uma ordem costuma ser bem mais fácil, e para uma função que se separa como \(g(x)h(y)\) as duas integrais podem ser feitas de forma independente.

## O que o valor significa

Quando o integrando é 1, a integral dupla é a área da região. Para um integrando geral, é o volume sob a superfície e acima do retângulo, que é a mesma interpretação que a integral simples tem como área sob uma curva uma dimensão abaixo.
