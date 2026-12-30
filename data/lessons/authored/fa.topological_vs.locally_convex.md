# Espaços localmente convexos

Um espaço localmente convexo é um espaço vetorial topológico cuja topologia possui uma base de vizinhanças da origem formada por conjuntos convexos. Essa hipótese é exatamente o que faz funcionar o teorema de separação de Hahn-Banach e a teoria dos funcionais de Minkowski, de modo que ela está por baixo de quase todos os teoremas sobre duais e topologias fracas.

## Topologias geradas por seminormas e vizinhanças convexas

Seja $X$ um espaço vetorial sobre $\mathbb{R}$ ou $\mathbb{C}$ com uma topologia $\tau$ que torna a adição e a multiplicação por escalar contínuas. Então $(X,\tau)$ é **localmente convexo** quando toda vizinhança $U$ de 0 contém uma vizinhança convexa $V$ de 0. A topologia é gerada por uma família $\mathcal{P}$ de seminormas quando os conjuntos $\{x: p(x)<\varepsilon\}$ para $p\in\mathcal{P}$ e $\varepsilon>0$ formam uma sub-base em 0. Para todo $x\in X$ e toda vizinhança $U$ de 0 devem existir finitas $p_1,\dots,p_n\in\mathcal{P}$ e $\varepsilon>0$ com $\bigcap_i\{p_i<\varepsilon\}\subseteq U$. A família separa pontos exatamente quando $p(x)=0$ para todo $p\in\mathcal{P}$ implica $x=0$, que é a condição de Hausdorff. Nenhuma seminorma isolada precisa controlar a topologia: uma família não enumerável é permitida, apenas interseções finitas entram em uma vizinhança básica.

## Funcionais de Minkowski de conjuntos absorventes e equilibrados

Seja $A\subseteq X$ absorvente, ou seja, para todo $x\in X$ existe algum $t>0$ com $x\in tA$, e equilibrado, ou seja, $\lambda A\subseteq A$ para todo escalar com $|\lambda|\le 1$. Seu funcional de Minkowski é $p_A(x)=\inf\{t>0: x\in tA\}$, com a convenção $\inf\varnothing=+\infty$.

## Teorema

Se $A$ também é convexo, então $p_A$ é uma seminorma e $\{x:p_A(x)<1\}\subseteq A\subseteq\{x:p_A(x)\le 1\}$.

### Esboço da demonstração

**Esboço da demonstração:** a homogeneidade positiva decorre do equilíbrio, a subaditividade decorre da convexidade porque $(s+t)^{-1}(sx+ty)$ é uma combinação convexa, e a finitude decorre da absorção. A convexidade de $A$ é essencial: sem ela a desigualdade triangular falha. Se $A$ é fechado e absorvente, então $A=\{p_A\le 1\}$.

## Fórmulas de Minkowski em caixas, elipses e losangos

Para a caixa $A=\{|x|\le a,\ |y|\le b\}$ em $\mathbb{R}^2$ o funcional de Minkowski é $p_A(x,y)=\max(|x|/a,|y|/b)$.

## Exemplo resolvido

No ponto escalonado $(a u,b v)$ seu valor é $\max(|u|,|v|)$: com $a=2$, $b=5$, $u=-3$, $v=2$ o ponto é $(-6,10)$ e o funcional de Minkowski é 3. Para a elipse $x^2/a^2+y^2/b^2\le 1$ o funcional de Minkowski é $\sqrt{x^2/a^2+y^2/b^2}$; com $a=3$, $b=5$ e o ponto $(9,20)$ o funcional de Minkowski é $\sqrt{9+16}=5$. Para o losango $|x|/a+|y|/b\le 1$ o funcional de Minkowski é $|x|/a+|y|/b$, que em $(a u,b v)$ vale $|u|+|v|$; com $a=2$, $b=7$ e $(u,v)=(3,-4)$ o funcional de Minkowski é 7. Cada fórmula é uma seminorma e é uma norma apenas quando o conjunto unitário tem núcleo vazio na direção relevante.

## Contraexemplo

Em $X=\mathbb{R}^2$ a seminorma $p(x,y)=|x|$ é localmente convexa e gerada por uma única seminorma, mas não é uma norma. Seu núcleo é a reta $\{(0,y)\}$, de modo que a topologia não é de Hausdorff e a afirmação de que toda topologia localmente convexa provém de uma única norma falha. O espaço de sequências com seminormas coordenadas $p_k(x)=|x_k|$ é um espaço localmente convexo de Hausdorff que não é normável, porque nenhuma norma isolada pode controlar todas as seminormas coordenadas.

### Erro comum

Tratar uma seminorma como se ela fosse automaticamente positiva definida, ou supor que localmente convexo significa normável. Uma seminorma pode se anular em um subespaço não trivial, e uma topologia localmente convexa pode precisar de infinitas seminormas sem nenhuma norma equivalente única.

## Conceitos relacionados

Esta aula se baseia em Espaços de Banach e Espaços topológicos. Ela prepara Seminormas e funcionais de Minkowski, Espaços de Fréchet e Pares duais.
