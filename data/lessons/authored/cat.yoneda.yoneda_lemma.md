# O lema de Yoneda

O lema de Yoneda é o cálculo fundamental da teoria das categorias: transformações naturais a partir de um funtor representável são determinadas por um único elemento do funtor alvo no objeto que representa. Ele transforma perguntas sobre transformações naturais em perguntas sobre conjuntos e elementos. Esta aula enuncia as formas covariante e contravariante, demonstra a bijeção e a aplica a funtores representáveis e hom-conjuntos.

## Definição e notação

**Lema de Yoneda.** Seja $\mathcal{C}$ uma categoria localmente pequena, seja $F:\mathcal{C}\to\mathbf{Set}$ um funtor e seja $A$ um objeto de $\mathcal{C}$. Existe uma bijeção natural $$\operatorname{Nat}(\operatorname{Hom}(A,-),F)\cong F(A)$$ que envia uma transformação natural $\alpha$ a $\alpha_A(1_A)$ e um elemento $u\in F(A)$ à transformação natural com componentes $\alpha_X(f)=F(f)(u)$.

## A bijeção de Yoneda

Os dois mapas são inversos. Se $u\in F(A)$ produz $\alpha$, então $\alpha_A(1_A)=F(1_A)(u)=u$. Se $\alpha$ é uma transformação natural e $u=\alpha_A(1_A)$, então, para $f:A\to X$, a naturalidade de $\alpha$ em $f$ dá $\alpha_X(f)=\alpha_X(f\circ1_A)=F(f)\circ\alpha_A(1_A)=F(f)(u)$. Assim, os dados de uma transformação natural são exatamente um elemento de $F(A)$. Em particular, para $F(X)=X^k$ em conjuntos e um conjunto $A$ com $n$ elementos, o número de transformações naturais é $n^k$.

## Yoneda contravariante para pré-feixes

Para um pré-feixe $F:\mathcal{C}^{\mathrm{op}}\to\mathbf{Set}$ há uma bijeção análoga $\operatorname{Nat}(\operatorname{Hom}(-,A),F)\cong F(A)$. Por exemplo, seja $F(X)$ o conjunto das $m$-uplas de subconjuntos de $X$; isto é contravariante porque uma função $X\to Y$ puxa subconjuntos para trás. Para um conjunto $A$ com $n$ elementos, $\mathcal{P}(A)$ tem $2^n$ subconjuntos, logo $F(A)$ tem $(2^n)^m=2^{nm}$ elementos e há $2^{nm}$ transformações naturais de $\operatorname{Hom}(-,A)$ para $F$.

## Transformações naturais entre representáveis

Tomando $F=\operatorname{Hom}(B,-)$ obtém-se $\operatorname{Nat}(\operatorname{Hom}(A,-),\operatorname{Hom}(B,-))\cong\operatorname{Hom}(B,A)$. As transformações naturais correspondem, portanto, a funções de $B$ para $A$. Com $|A|=a$ e $|B|=b$ em conjuntos finitos, há $a^b$ tais transformações. Esta é a explicação de Yoneda para a plena fidelidade do mergulho de Yoneda.

## Teorema e esboço de demonstração

**Teorema (demonstração do lema de Yoneda).** Para todo funtor $F:\mathcal{C}\to\mathbf{Set}$ e objeto $A$, a avaliação na identidade dá uma bijeção $\operatorname{Nat}(\operatorname{Hom}(A,-),F)\cong F(A)$, natural em $A$ e $F$.

- Demonstração. Defina $\Phi(\alpha)=\alpha_A(1_A)$ e $\Psi(u)=\alpha^{(u)}$, onde $\alpha^{(u)}_X(f)=F(f)(u)$. Para $u\in F(A)$, $\Phi(\Psi(u))=F(1_A)(u)=u$. Para uma transformação natural $\alpha$ e qualquer $f:A\to X$, a naturalidade diz que $\alpha_X(f)=\alpha_X(f\circ1_A)=F(f)(\alpha_A(1_A))=F(f)(\Phi(\alpha))$, logo $\alpha=\Psi(\Phi(\alpha))$. Portanto, $\Phi$ e $\Psi$ são bijeções inversas. A naturalidade em $A$ e $F$ segue diretamente da fórmula $\alpha_X(f)=F(f)(u)$ e é verificada compondo com morfismos e transformações naturais.

## Exemplo resolvido

Em $\mathbf{Set}$, seja $F(X)=X^2$ e seja $A$ um conjunto com 5 elementos. Então $F(A)$ tem $5^2=25$ elementos, logo há 25 transformações naturais de $\operatorname{Hom}(A,-)$ para $F$. Para o pré-feixe das 2-uplas de subconjuntos, com $A$ um conjunto de 3 elementos, $F(A)$ tem $(2^3)^2=64$ elementos, logo há 64 transformações naturais de $\operatorname{Hom}(-,A)$ para $F$. As transformações naturais de $\operatorname{Hom}(A,-)$ para $\operatorname{Hom}(B,-)$ são em número de $4^3=64$ quando $|A|=4$ e $|B|=3$.

## Contraexemplo e erro comum

A bijeção de Yoneda exige um funtor covariante para o hom covariante e um funtor contravariante para o hom contravariante. Tentar aplicar a fórmula covariante a $\operatorname{Hom}(-,A)$ dá a variância errada e uma contagem incorreta. Além disso, o lema calcula transformações naturais para qualquer funtor $F$, não apenas isomorfismos naturais; estes exigem uma condição adicional de elemento universal.

### Erro comum

Um erro comum é confundir os dois lados e pensar que o número de transformações naturais é a cardinalidade de $F$ no domínio de uma componente. O conjunto correto é $F(A)$, onde $A$ é o argumento fixo que representa o funtor hom. Para $\operatorname{Hom}(A,-)$ a contagem é $|F(A)|$, e não $|F(X)|$ para outro objeto $X$.

## Conceitos relacionados

Esta aula se apoia em funtores representáveis e transformações naturais. Ela leva ao mergulho de Yoneda, aos elementos universais, às adjunções e ao mergulho plenamente fiel de qualquer categoria em pré-feixes.
