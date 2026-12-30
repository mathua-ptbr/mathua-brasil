# Área de superfície de um gráfico

## O elemento de área

Para uma superfície dada por \(z = f(x,y)\) acima de uma região no plano, um pequeno retângulo \(dx\,dy\) no plano cobre uma faixa inclinada cuja área é maior por um fator de

\[\sqrt{1 + f_x^2 + f_y^2}.\]

O fator é o comprimento do produto vetorial dos dois vetores tangentes, e é por isso que ele depende das duas derivadas parciais: uma superfície que se inclina em duas direções se estende nas duas.

## Um plano inclinado

Para \(z = 2x + 2y\) sobre um retângulo de lados \(p\) e \(q\), o fator é \(\sqrt{1 + 4 + 4} = 3\), uma constante. A área é, portanto, \(3pq\), três vezes a área do retângulo sobre o qual ela se apoia.

Uma superfície plana com \(f_x = f_y = 0\) dá o fator 1, o que recupera a área comum; a integral de superfície sobre o plano \(z = 0\) é apenas uma integral dupla.

## Quando o fator varia

Para uma superfície curva, o fator varia de ponto a ponto e permanece dentro da integral. Para \(z = x^2\), o fator é \(\sqrt{1 + 4x^2}\), que cresce com \(x\), de modo que retângulos iguais no plano cobrem faixas maiores à medida que \(x\) cresce.

Essa é a diferença entre a integral de superfície e a integral dupla: a integral de superfície conta a área inclinada, e a integral dupla conta a sombra.
