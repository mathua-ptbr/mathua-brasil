# Teorema de Krein-Milman

O teorema de Krein-Milman afirma que um conjunto convexo compacto em um espaço localmente convexo de Hausdorff é a envoltória convexa fechada de seus pontos extremos. Ele permite reduzir a otimização sobre um conjunto convexo grande à otimização sobre seus pontos extremos e é a razão estrutural pela qual os exemplos do simplex e da bola têm descrições finitas de vértices.

## Pontos extremos e o teorema de Krein-Milman

Um ponto $x$ de um conjunto convexo $K$ é **extremo** quando $x=ty+(1-t)z$ com $y,z\in K$ e $0<t<1$ força $y=z=x$. Seja $K$ um subconjunto convexo compacto não vazio de um espaço vetorial topológico localmente convexo de Hausdorff $X$.

## Teorema

Então $K$ é igual à envoltória convexa fechada de seu conjunto de pontos extremos $\operatorname{ext}(K)$: $K=\overline{\operatorname{conv}}(\operatorname{ext}(K))$. Em particular, $\operatorname{ext}(K)\ne\varnothing$. As hipóteses de compacidade, convexidade, não vacuidade e de espaço localmente convexo de Hausdorff são todas utilizadas.

### Esboço da demonstração

A demonstração usa o lema de Zorn sobre a família de subconjuntos convexos compactos de $K$ ordenada pela inclusão reversa e um argumento de separação para mostrar que um elemento minimal é um conjunto unitário, o qual deve ser um ponto extremo.

## Envoltórias convexas fechadas de pontos extremos

A igualdade no teorema de Krein-Milman é um enunciado sobre a envoltória convexa fechada: todo $x\in K$ é limite fraco ou na norma de combinações convexas finitas de pontos extremos quando o espaço é localmente convexo. Não se pode substituir a envoltória convexa fechada pela envoltória convexa algébrica em dimensão infinita. Em dimensão finita, Carathéodory reduz o número de pontos necessários a no máximo $\dim X+1$, enquanto em dimensão infinita um ponto pode exigir um processo de limite infinito mesmo quando o conjunto é compacto.

## Exemplo resolvido

Para a bola unitária de $\ell^1_n$, os pontos extremos são precisamente os vetores coordenados $\pm e_i$, e há $2n$ deles: para $n=16$ há 32, e para uma bola de raio positivo $r$ os pontos extremos são $\pm r e_i$ com a mesma contagem. A envoltória convexa fechada desses $2n$ pontos é o politopo cruzado $\{|x_1|+\cdots+|x_n|\le r\}$.

## Pontos extremos de bolas de l1, simplexos e segmentos

Para o simplexo padrão escalonado $S=\{x\in\mathbb{R}^n:x_i\ge0,\ \sum x_i\le r\}$ com $r>0$, os pontos extremos são 0 e $r e_1,\dots,r e_n$, o que dá $n+1$ vértices; para $n=35$ e $r=4$ há 36 pontos extremos. Em um segmento entre dois pontos $P=(nA,0)$ e $Q=(0,nB)$, os pontos extremos são os dois extremos. Uma combinação convexa com peso baricêntrico $k/n$ em $P$ e $(n-k)/n$ em $Q$ é o ponto $(kA,(n-k)B)$. Para $n=5$, $k=2$, $A=3$ e $B=4$, o ponto é $(6,12)$ e a soma de suas coordenadas é $6+12=18$. Todo ponto desse tipo pertence à envoltória convexa fechada dos dois extremos, como o teorema prevê.

## Contraexemplo

O intervalo aberto $K=(0,1)$ em $\mathbb{R}$ é convexo e não vazio, mas não é compacto, e não possui nenhum ponto extremo: para qualquer $x\in(0,1)$, escolha $t\in(0,1)$ suficientemente pequeno para que $x-t$ e $x+t$ permaneçam em $(0,1)$; então $x$ é o ponto médio desses dois pontos distintos. Isso mostra por que a compacidade ou a condição de fechado não podem ser dispensadas no teorema de Krein-Milman. O intervalo fechado $[0,1]$ restaura a compacidade e seus pontos extremos são 0 e 1.

### Erro comum

Supor que o teorema de Krein-Milman fornece todo ponto de um conjunto convexo compacto de dimensão infinita como combinação convexa finita de pontos extremos, ou esquecer de verificar que o conjunto é compacto e convexo. O teorema fornece a envoltória convexa fechada e, em dimensão infinita, o fecho é essencial.

## Conceitos relacionados

Esta aula se apoia no teorema de Banach-Alaoglu e na teoria básica dos espaços topológicos. Ela prepara o terreno para Pontos extremos e faces, teoria de Choquet e otimização sobre conjuntos convexos compactos.
