# Intervalos Encaixados

**Propriedade dos intervalos encaixados:** uma sequência decrescente de intervalos fechados, limitados e não vazios tem interseção não vazia e, quando seus comprimentos tendem a zero, a interseção é um único ponto.

## A propriedade

Tome intervalos que se encolhem uns dentro dos outros: cada um está contido no anterior, todos são fechados e limitados, e nenhum é vazio. Sua interseção não é vazia. A demonstração olha para os extremos esquerdos, que aumentam, e para os extremos direitos, que diminuem. Os extremos esquerdos crescentes são limitados superiormente por todo extremo direito, logo, pela completude, têm um supremo, e esse supremo pertence a todos os intervalos. Quando os comprimentos tendem a zero, o supremo é forçado a ser o único ponto comum.

## Por que o fechamento importa

A palavra fechado no enunciado tem função real. Os intervalos abertos de zero a um sobre n são encaixados, não vazios, limitados e encolhem, mas sua interseção é vazia, porque nenhum número positivo é menor que todo um sobre n. O fechamento mantém o ponto limite dentro de cada intervalo; ao abandoná-lo, o ponto comum escapa. A limitação também tem função: raios encaixados, como os intervalos de n ao infinito, têm interseção vazia.

## O método da bisseção

Os intervalos encaixados são a máquina por trás de vários teoremas de existência. Para localizar um ponto com uma propriedade desejada, divida o intervalo atual ao meio e mantenha a metade que ainda tem a propriedade; as metades formam uma sequência encaixada cujo único ponto comum é a resposta. É assim que o teorema do valor intermediário encontra uma raiz e que o teorema de Bolzano-Weierstrass extrai uma subsequência convergente. O método também é prático: ele limita a posição da resposta ao comprimento atual.
