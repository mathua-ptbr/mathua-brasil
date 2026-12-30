# Operadores unitários

Um operador unitário é uma isometria sobrejetora de um espaço de Hilbert, equivalentemente um operador limitado que satisfaz $U^*U=UU^*=I$. Os operadores unitários preservam produtos internos, têm espectro sobre a circunferência unitária e formam um grupo topológico cuja componente de dimensão finita tem dimensão $n^2$.

## Operadores unitários preservam produtos internos

Seja $H$ um espaço de Hilbert complexo e $U\in B(H)$. Então $U$ é **unitário** quando $U^*U=UU^*=I$, equivalentemente $U$ é uma isometria sobrejetora.

## Teorema

Se $U$ é unitário, então $U^{-1}=U^*$ e $\langle Ux,Uy\rangle=\langle x,y\rangle$ para todos $x,y$; tomando $y=x$ obtém-se $\|Ux\|=\|x\|$. Reciprocamente, uma isometria sobrejetora preserva produtos internos pela identidade de polarização e satisfaz $U^*U=I$ e $UU^*=I$.

### Esboço da demonstração

Para um operador unitário $U$ temos $\langle Ux,Uy\rangle=\langle x,U^*Uy\rangle=\langle x,y\rangle$; tomando $y=x$ obtém-se $\|Ux\|=\|x\|$, e a recíproca segue da polarização.

## Exemplo resolvido

Para o vetor $x=s(p,q)$ com escala $s=10$ e catetos pitagóricos $p=9$, $q=40$ de hipotenusa 41, a norma é $10\cdot41=410$ e $\|Ux\|=410$ para todo operador unitário $U$.

O espectro de um operador unitário está sobre a circunferência unitária $\{\lambda\in\mathbb{C}:|\lambda|=1\}$: se $Ux=\lambda x$ com $x\ne0$, então $\|x\|=\|Ux\|=|\lambda|\|x\|$, e o teorema espectral estende a conclusão a todo o espectro.

## O grupo unitário e sua dimensão

Os operadores unitários sobre um espaço de Hilbert formam um grupo sob composição, com identidade $I$ e inverso $U^*$. Sobre $\mathbb{C}^n$ o grupo $U(n)$ é um grupo de Lie compacto de dimensão real $n^2$: seu espaço tangente na identidade é formado por matrizes $n\times n$ anti-hermitianas, um espaço vetorial real de dimensão $n^2$. Um produto direto de $k$ cópias de $U(n)$ tem dimensão real $kn^2$; com $k=3$ e $n=29$ isso é $3\cdot29^2=2523$. A operação do grupo e a inversão são contínuas na norma de operador, logo $U(H)$ é um grupo topológico. Em dimensão finita toda isometria é sobrejetora, portanto unitária; em dimensão infinita uma isometria precisa apenas satisfazer $U^*U=I$, e sua imagem pode ser um subespaço fechado próprio.

## Subespaços fixos e subespaços móveis

Seja $U$ unitário sobre $\mathbb{C}^n$ e suponha que o autovalor 1 tenha multiplicidade $m$. O subespaço fixo $\ker(U-I)$ tem então dimensão $m$. Como $U-I$ é normal e o espaço é de dimensão finita, sua imagem é o complemento ortogonal do seu núcleo, logo $\operatorname{ran}(U-I)=(\ker(U-I))^\perp$ e $\dim\operatorname{ran}(U-I)=n-m$. Com $n=29$ e $m=19$ a dimensão da imagem de $U-I$ é 10. De modo mais geral, as projeções espectrais de um operador unitário são ortogonais, autoespaços distintos são ortogonais e a soma de todas as projeções espectrais sobre a circunferência unitária é a identidade. A transformação de Cayley $U=(I-iA)^{-1}(I+iA)$ leva operadores autoadjuntos sem autovalor 1 em operadores unitários e explica por que operadores unitários e operadores autoadjuntos têm teorias espectrais paralelas.

## Contraexemplo

O deslocamento unilateral $S$ sobre $\ell^2$ definido por $Se_n=e_{n+1}$ é uma isometria: $\|Sx\|=\|x\|$ para todo $x$ e $S^*S=I$. No entanto, $SS^*$ é a projeção ortogonal sobre $\{e_1\}^\perp$, e não $I$, logo $S$ não é sobrejetor e não é unitário. Isso refuta a afirmação de que toda isometria de um espaço de Hilbert é unitária; a sobrejetividade ou a segunda identidade $SS^*=I$ é essencial em dimensão infinita.

### Erro comum

Supor que toda matriz unitária tem autovalores apenas $\pm1$, ou esquecer que em um espaço de Hilbert complexo uma isometria em dimensão infinita não precisa ser sobrejetora. Os autovalores de um operador unitário podem estar em qualquer ponto da circunferência unitária, e o deslocamento é a isometria padrão que não é unitária.

## Conceitos relacionados

Esta aula se apoia em Operadores normais e na decomposição polar de números complexos. Ela prepara o teorema de Stone, o teorema espectral para operadores normais e a teoria espectral de grupos de simetrias.
