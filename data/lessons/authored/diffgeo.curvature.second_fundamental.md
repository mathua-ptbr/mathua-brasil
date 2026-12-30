# Segunda forma fundamental

A segunda forma fundamental mede como uma subvariedade imersa se curva dentro de uma variedade ambiente. Juntamente com a curvatura intrínseca, ela obedece à equação de Gauss.

## Definição

Seja $f:\Sigma^k\to M^n$ uma imersão isométrica com normal unitária $\nu$ no caso de hipersuperfície $n=k+1$. O operador de forma é $S(X)=-\nabla^M_X\nu$ para campos tangentes $X$, e a segunda forma fundamental é
$$\mathrm{II}(X,Y)=\langle\nabla^M_XY-\nabla^\Sigma_XY,\nu\rangle=\langle S(X),Y\rangle.$$
A fórmula de Gauss decompõe $\nabla^M_XY=\nabla^\Sigma_XY+\mathrm{II}(X,Y)\nu$. As curvaturas principais são os autovalores de $S$. A curvatura média é $H=\frac1k\operatorname{tr}S$ e, para uma superfície em $\mathbb R^3$, a curvatura gaussiana é $K=\det S=k_1k_2$. Em codimensão maior que um, $\mathrm{II}$ tem valores no fibrado normal e não há um único operador de forma escalar.

## Teorema e demonstração

**Teorema.** Equação de Gauss: para vetores tangentes $X,Y,Z,W$ em uma subvariedade imersa,
$$\langle R^M(X,Y)Z,W\rangle=\langle R^\Sigma(X,Y)Z,W\rangle+\langle\mathrm{II}(X,Z),\mathrm{II}(Y,W)\rangle-\langle\mathrm{II}(X,W),\mathrm{II}(Y,Z)\rangle.$$
Para uma superfície em $\mathbb R^3$, isso se reduz ao Teorema Egregium $K_\Sigma=\det S=k_1k_2$. Escolher a normal unitária oposta substitui $S$ por $-S$, deixa a curvatura gaussiana inalterada e muda o sinal da curvatura média.

**Esboço da demonstração.** Insira a fórmula de Gauss na definição da curvatura ambiente $R^M(X,Y)Z$ e separe as partes tangencial e normal. Os termos tangenciais fornecem a curvatura intrínseca mais termos quadráticos em $\mathrm{II}$ provenientes das partes normais das derivadas covariantes; os termos normais fornecem a equação de Codazzi. Derivar $\langle X,\nu\rangle=0$ fornece $\langle\nabla^M_X\nu,Y\rangle=-\langle\nu,\nabla^M_XY\rangle=-\mathrm{II}(X,Y)$, o que identifica $S$ com $\mathrm{II}$ por meio da métrica. Em codimensão um, a reta normal é unidimensional, então a componente normal é um escalar e a expressão quadrática se reduz ao determinante de $S$ no 2-plano tangente. Substituir $\nu$ por $-\nu$ inverte todas as entradas de $\mathrm{II}$ e $S$.

## Exemplo resolvido

Considere o parabolóide $z=x^2+y^2$ na origem com normal unitária apontando para cima. O gráfico tem derivadas primeiras nulas em $(0,0)$ e hessiana $\operatorname{diag}(2,2)$, então a segunda forma fundamental na origem tem matriz $\operatorname{diag}(2,2)$. Logo $k_1=k_2=2$, curvatura gaussiana $K=2\cdot2=4$, curvatura média $H=(2+2)/2=2$, e o traço do operador de forma é 4.

## Contraexemplo

A sela $z=xy$ na origem tem curvaturas principais 1 e $-1$. Sua curvatura gaussiana é $K=-1$ e sua curvatura média é $H=0$, ilustrando uma superfície mínima que não é plana. Uma curva em $\mathbb R^3$ tem codimensão dois e sua segunda forma fundamental tem valores vetoriais no plano normal, de modo que não se aplica nenhuma fórmula escalar única para a curvatura principal.

## Erros comuns

A segunda forma fundamental não é um tensor intrínseco da subvariedade; ela muda ao se curvar a subvariedade no espaço ambiente. Escolher a normal oposta muda o sinal de $\mathrm{II}$ e da curvatura média para uma superfície em $\mathbb R^3$, enquanto a curvatura gaussiana é invariante porque $\det(-S)=\det S$ em dimensão dois.

## Conceitos relacionados

Baseia-se em imersões e submersões e em métricas riemannianas. Conduz a subvariedades mínimas, Gauss-Bonnet e às equações de Codazzi e de Gauss.
