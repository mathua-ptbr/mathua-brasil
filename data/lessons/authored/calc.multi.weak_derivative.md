# Derivadas fracas

Uma derivada fraca transfere a derivada para uma função teste.

## A definição por integração por partes

Uma função \(v\) é a derivada fraca de \(u\) quando a integral de \(u\) contra uma derivada teste é igual a menos a integral de \(v\) contra a função teste.

As funções teste são suaves e se anulam perto da fronteira, de modo que nenhum termo de fronteira aparece. Toda derivada clássica também é uma derivada fraca. A identidade deve valer para toda função teste.

Para \(u(x)=x^{2}\) e a função teste \(\phi=x(1-x)\), ambos os lados são iguais a \(-1/6\).

## Um exemplo com um canto

Tome \(u(x)=|x|\) no intervalo de -1 a 1, que não tem derivada em 0.

A derivada fraca existe e é igual a -1 na metade esquerda e 1 na metade direita, porque o canto cancela os termos de fronteira. Seu quadrado integra para 2.

A norma em \(H^{1}\) é a raiz quadrada de \(2/3+2\), aproximadamente 1,633.

## Regularidade de Sobolev

Cada derivada fraca em \(L^{2}\) eleva a ordem de Sobolev em uma unidade.

A função \(|x|\) está em \(H^{1}\), mas não em \(H^{2}\), pois sua derivada dá um salto. Uma função com derivada contínua, como \(x^{2}\), está em \(H^{2}\) com segunda derivada fraca igual a 2.

O salto é o que impede a subida em um único ponto.
