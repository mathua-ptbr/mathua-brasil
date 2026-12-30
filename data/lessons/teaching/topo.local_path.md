# Espaços Localmente Conexos por Caminhos

**Localmente conexo por caminhos:** $X$ é localmente conexo por caminhos se todo ponto possui uma base de vizinhanças formada por conjuntos conexos por caminhos. Ser localmente conexo por caminhos e conexo implica ser conexo por caminhos.

## Resolvido: as bolas euclidianas dão conta do recado

Verifique $\mathbb{R}^n$ em um ponto $x$:

1. Tome qualquer bola $B$ em torno de $x$; as bolas formam uma base de vizinhanças.
2. Quaisquer dois pontos de $B$ se ligam pelo segmento de reta, que permanece em $B$ por convexidade.
3. Logo, cada vizinhança básica é conexa por caminhos.

Assim, as variedades são localmente conexas por caminhos: são localmente euclidianas, portanto localmente semelhantes a bolas.

## Resolvido: o teorema-ponte

Prove que conexo mais localmente conexo por caminhos resulta em conexo por caminhos:

1. Fixe $x$; o conjunto $U$ dos pontos alcançáveis a partir de $x$ por caminhos é aberto, pois vizinhanças conexas por caminhos estendem a alcançabilidade.
2. O complementar também é aberto: pontos fora de $U$ possuem vizinhanças conexas por caminhos que não intersectam $U$.
3. Em um espaço conexo, um dos dois abertos é vazio, logo $U$ é tudo.

Assim, os dados locais de caminhos se reúnem em caminhos globais exatamente quando o espaço se mantém unido.

## Quando os caminhos locais falham

Examine o espaço-pente em um ponto da base:

1. Toda vizinhança da base contém segmentos dos dentes mais os vãos entre os dentes.
2. Nenhuma dessas vizinhanças é conexa por caminhos: os caminhos não conseguem atravessar os vãos próximos à base.
3. Contudo, o pente inteiro é conexo por caminhos por meio de rotas que passam pela alça superior.

Portanto, ser conexo por caminhos não implica ser localmente conexo por caminhos; o pente é o contraexemplo padrão, e $\mathbb{Q}$ não é nem uma coisa nem outra.
