# Operadores de Fredholm

Um operador de Fredholm entre espaços de Banach tem núcleo e conúcleo de dimensão finita e imagem fechada. O teorema de Atkinson caracteriza os operadores de Fredholm como aqueles invertíveis a menos de operadores compactos, e o índice de Fredholm é invariante sob perturbações compactas.

## Operadores de Fredholm e o teorema de Atkinson

Seja $T:X\to Y$ limitado. Então $T$ é **de Fredholm** quando $\dim\ker T<\infty$, a imagem $\operatorname{ran}T$ é fechada e $\dim(Y/\operatorname{ran}T)<\infty$; esta última dimensão é $\dim\operatorname{coker}T$.

## Teorema

O teorema de Atkinson afirma que $T$ é de Fredholm se, e somente se, existem operadores limitados $S_1,S_2$ tais que $S_1T-I$ e $TS_2-I$ são compactos, equivalentemente, $T$ é invertível na álgebra de Calkin $B(X)/K(X)$.

### Esboço da demonstração

**Esboço da demonstração:** quando $T$ é de Fredholm com imagem fechada, escolha complementos de dimensão finita $X_0$ para $\ker T$ e $Y_0$ para $\operatorname{ran}T$; então $T|_{X_0}:X_0\to\operatorname{ran}T$ é um isomorfismo limitado e estender seu inverso por zero em $Y_0$ fornece operadores cujo erro em relação a $T$ tem posto finito e, portanto, é compacto. Reciprocamente, um inverso a menos de perturbação compacta força o núcleo e o conúcleo a terem dimensão finita, pois um operador compacto não pode ser a identidade em um subespaço de dimensão infinita.

## Índice de deslocamentos e somas diretas

Para o deslocamento unilateral $S:\ell^2\to\ell^2$ dado por $Se_n=e_{n+1}$, o núcleo é $\{0\}$.

## Exemplo resolvido

A imagem é o subespaço fechado $\{e_1\}^\perp$ de codimensão 1, logo $\operatorname{index}(S)=0-1=-1$. O índice é aditivo sob composição, portanto $\operatorname{index}(S^k)=k\operatorname{index}(S)=-k$; para $k=7$ isso dá $-7$. O adjunto $S^*$ tem núcleo gerado por $e_1$ de dimensão 1 e imagem todo o $\ell^2$, pois $S^*e_{n+1}=e_n$, de modo que $\operatorname{index}(S^*)=1-0=+1$. Uma soma direta de $a$ cópias de $S$ e $b$ cópias de $S^*$ tem índice $-a+b$. Com $a=14$ e $b=5$ isso dá $-9$. Esses exemplos com deslocamentos calibram a convenção de sinal em todo cálculo de índice.

## Invariância sob perturbação compacta e produtos

Se $S$ e $T$ são de Fredholm, então $TS$ é de Fredholm e $\operatorname{index}(TS)=\operatorname{index}(T)+\operatorname{index}(S)$; com índices $a=-4$ e $b=9$ o produto tem índice 5. Se $K$ é compacto, então $T+K$ é de Fredholm sempre que $T$ for, e $\operatorname{index}(T+K)=\operatorname{index}(T)$. **Esboço da demonstração:** o teorema de Atkinson fornece inversos a menos de perturbação compacta e a aditividade do índice decorre da sequência exata $0\to\ker S\to\ker TS\to\ker T\to\operatorname{coker}S\to\operatorname{coker}TS\to\operatorname{coker}T\to0$ tomando dimensões alternadas. Para uma perturbação compacta, a aplicação $t\mapsto T+tK$ permanece dentro do conjunto aberto dos operadores de Fredholm para $t\in[0,1]$, e o índice é localmente constante nesse conjunto aberto porque é igual ao índice de uma trivialização próxima do fibrado conúcleo.

## Contraexemplo

O operador diagonal compacto $D=\operatorname{diag}(1/n)$ em $\ell^2$ é injetor: $Dx=0$ implica $x_n/n=0$ para todo $n$, logo $x=0$. Sua imagem é densa porque contém todas as sequências de suporte finito, mas a imagem não é fechada: os vetores $y^{(m)}=(1,1/2,\ldots,1/m,0,\ldots)$ convergem em $\ell^2$ para $y=(1/n)$, que não está na imagem de $D$ porque a única pré-imagem é $(1,1,\ldots)\notin\ell^2$. Portanto $\operatorname{coker}D$ tem dimensão infinita e $D$ não é de Fredholm, apesar de ser injetor com imagem densa.

### Erro comum

Pensar que injetividade mais imagem densa implica ser de Fredholm, ou esquecer a exigência de imagem fechada na definição. Verifique também o sinal do índice: o deslocamento unilateral tem índice $-1$, não $+1$. Um operador limitado com imagem densa não fechada pode ter núcleo de dimensão finita e ainda assim não ser de Fredholm.

## Conceitos relacionados

Esta aula se apoia em Operadores compactos, Espectro essencial e Teoria de operadores em espaços de Banach. Ela prepara Índice de Fredholm, Operadores de Toeplitz e Teoria do índice.
