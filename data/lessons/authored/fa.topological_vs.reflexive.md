# Espaços de Banach reflexivos

Um espaço de Banach $X$ é reflexivo quando sua imersão canônica no bidual $X^{**}$ é sobrejetora. A reflexividade garante a compacidade fraca da bola unitária fechada, a existência de limites fracos para sequências limitadas e um pareamento dual simétrico, e falha para $\ell^1$, $\ell^\infty$ e $c_0$.

## Imersão canônica e reflexividade

Para um espaço normado $X$, defina $J:X\to X^{**}$ por $J(x)(f)=f(x)$ para $x\in X$ e $f\in X^*$. Para todo $x\in X$ e $f\in X^*$ tem-se $|J(x)(f)|=|f(x)|\le\|x\|\|f\|$, logo $\|Jx\|\le\|x\|$. O teorema de Hahn-Banach fornece $f\in X^*$ com $\|f\|=1$ e $f(x)=\|x\|$ para $x\ne0$, de modo que $\|Jx\|=\|x\|$. Assim, $J$ é uma isometria linear. O espaço $X$ é **reflexivo** quando $J$ é sobrejetora. Um espaço normado reflexivo é automaticamente um espaço de Banach, pois é isométrico ao espaço completo $X^{**}$. Em dimensão finita, $\dim X^{**}=\dim X^{**}$ e $\dim X^{**}=\dim X=n$, e a isometria é um isomorfismo, logo todo espaço normado de dimensão finita é reflexivo.

## Teorema

Um espaço de Hilbert $H$ é reflexivo: $H^*$ identifica-se com $H$, e tomar duais duas vezes retorna $H$ sob a aplicação canônica.

## Normas duais e representação de Riesz

### Esboço da demonstração

O teorema da representação de Riesz identifica $H^*$ com $H$ por meio de $f_y(x)=\langle x,y\rangle$ e mostra que $\|f_y\|=\|y\|$. Tomar duais duas vezes retorna $H$ sob a aplicação canônica.

## Exemplo resolvido

Para $y=(-64,-120)$ escrito como $8(-8,-15)$, a norma é $8\sqrt{64+225}=8\cdot17=136$.

Para o espaço $\mathbb{R}^2$ com a norma $\ell^1$, a norma dual de $f(x,y)=ax+by$ é a norma $\ell^\infty$ $\max(|a|,|b|)$, pois os pontos extremos da bola unitária de $\ell^1$ são $(\pm1,0)$ e $(0,\pm1)$. Com $a=10$ e $b=-4$, a norma dual é 10. De modo mais geral, $\ell^p$ é reflexivo para $1<p<\infty$, pois seu dual é $\ell^q$ com $q=p/(p-1)$, cujo dual é novamente $\ell^p$ sob o pareamento canônico.

## Reflexividade, compacidade fraca e verificações em dimensão finita

O teorema de James caracteriza a reflexividade por meio da compacidade: $X$ é reflexivo se, e somente se, sua bola unitária fechada é fracamente compacta. Combinado com Eberlein-Smulian, isso fornece outra condição equivalente para espaços de Banach: toda sequência limitada tem uma subsequência fracamente convergente. É por isso que os espaços reflexivos são o ambiente natural para os métodos diretos do cálculo variacional: uma sequência minimizante limitada tem uma subsequência fracamente convergente, e a semicontinuidade inferior passa o limite a um minimizador. A topologia fraca e a topologia fraca-estrela em $X^*$ coincidem quando $X$ é reflexivo, pois $X^{**}=J(X)$. Essas equivalências exigem a completude de $X$ quando enunciadas para espaços de Banach; para um espaço normado geral, é preciso distinguir a compacidade fraca da bola da reflexividade no sentido da sobrejetividade de $J$.

## Contraexemplo

O espaço $\ell^1$ não é reflexivo. Seu dual é $\ell^\infty$ e $(\ell^1)^{**}=(\ell^\infty)^*$ contém propriamente a imagem canônica de $\ell^1$, por exemplo, um limite de Banach finitamente aditivo em $\ell^\infty$ que se anula em $c_0$ e não é dado por avaliação contra nenhum elemento de $\ell^1$. Do mesmo modo, a bola unitária fechada de $c_0$ não é fracamente compacta, ainda que seja fechada na norma e limitada.

### Erro comum

Pensar que a imersão canônica $J$ é sobrejetora para todo espaço de Banach, ou que $\|Jx\|=\|x\|$ é consequência da reflexividade. A isometria vale em todo espaço normado pelo teorema de Hahn-Banach; apenas a sobrejetividade é a condição extra de reflexividade.

## Conceitos relacionados

Esta aula baseia-se em Banach-Alaoglu e na convergência fraca em espaços métricos. Ela prepara os métodos de compacidade fraca, a teoria espectral e a teoria da dualidade dos espaços localmente convexos.
