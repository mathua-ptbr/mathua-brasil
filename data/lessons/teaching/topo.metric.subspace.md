# A Topologia de Subespaço

**Topologia de subespaço:** Para um subconjunto $A$ de um espaço $X$, os conjuntos abertos de $A$ são exatamente os traços $A \cap U$ com $U$ aberto em $X$. Esta é a topologia mais grosseira que torna a inclusão de $A$ em $X$ contínua.

## Restringindo os abertos

A topologia de subespaço mantém os abertos do espaço ambiente, mas os recorta em $A$. Um conjunto pode ser aberto em $A$ sem ser aberto em $X$, porque os pontos fora de $A$ não estão mais disponíveis para testemunhar a abertura. A definição também torna a aplicação de inclusão contínua por construção.

## Resolvido: um conjunto aberto dentro de [0,1]

1. Tome $A = [0,1]$ como subespaço de $\mathbb{R}$.
2. O conjunto $[0, 1/2)$ é o traço de $(-1, 1/2)$, que é aberto em $\mathbb{R}$.
3. Logo $[0, 1/2)$ é aberto no subespaço, embora não seja aberto em $\mathbb{R}$: nenhuma bola em torno de 0 permanece dentro dele.

## Quais propriedades são herdadas

A propriedade de Hausdorff e a metrizabilidade passam para subespaços: os abertos separadores do espaço ambiente podem ser intersectados com $A$. Compacidade e conexidade nem sempre passam, porque o subespaço pode omitir os pontos que faziam o espaço ambiente se comportar de certa maneira. A abertura e o fechamento são relativos: um subespaço pode ter conjuntos que são ambos, ou nenhum dos dois, mesmo quando o espaço ambiente é conexo.
