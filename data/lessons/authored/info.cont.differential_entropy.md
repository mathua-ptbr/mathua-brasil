# Entropia diferencial de variáveis aleatórias contínuas

A entropia diferencial estende a entropia de Shannon a variáveis aleatórias contínuas integrando contra uma densidade de probabilidade. Diferentemente da entropia discreta, ela pode ser negativa e depende das unidades de medida, de modo que afirmações cuidadosas sobre escala e aproximação são essenciais.

## Definição e escala da entropia diferencial

Seja $X$ uma variável aleatória contínua com densidade $f$ com suporte em um conjunto mensurável onde a integral converge. Sua entropia diferencial em bits é
$$h(X)=-\int_{\mathbb R} f(x)\log_2 f(x)\,dx.$$
Se $a\ne 0$ e $Y=aX$, então $f_Y(y)=f_X(y/a)/|a|$ e a substituição fornece
$$h(aX)=h(X)+\log_2|a|.$$
A entropia diferencial não é invariante sob mudanças de unidade e pode ser negativa: uma variável uniforme em um intervalo de comprimento $1/2$ tem $h=\log_2(1/2)=-1$ bit. Ela é igual ao limite da entropia discreta quantizada a menos de $-\log_2\Delta$ quando o passo $\Delta$ é pequeno.

## Entropia diferencial de famílias padrão

Para a lei uniforme em $[a,b]$, a densidade é $1/(b-a)$ no intervalo, logo $h=\log_2(b-a)$ bits. Para uma gaussiana $N(\mu,\sigma^2)$, a integração direta fornece
$$h(X)=\tfrac12\log_2(2\pi e\sigma^2).$$
Para uma variável exponencial com média $\mu$, a densidade é $e^{-x/\mu}/\mu$ em $[0,\infty)$ e $h(X)=\log_2(e\mu)$. Para uma variável de Laplace com escala $b$, a densidade é $e^{-|x|/b}/(2b)$ e $h(X)=\log_2(2eb)$. Cada fórmula tem dimensão de bits e se desloca por $\log_2|a|$ sob reescalonamento por $a$.

## Aproximação discreta e entropia relativa

Para um quantizador escalar uniforme com passo $\Delta$, a probabilidade da célula é aproximadamente $f(x)\Delta$ e a entropia discreta satisfaz
$$H(X^{\Delta})\approx h(X)+\log_2\frac1{\Delta}$$
quando $\Delta\to 0$ para densidades integráveis à Riemann com caudas suficientemente regulares. Para duas densidades $f$ e $g$, a divergência KL contínua $D(f\Vert g)=\int f\log_2(f/g)\,dx$ é invariante sob uma mudança de variável diferenciável e invertível aplicada a ambas as densidades, pois o jacobiano se cancela, enquanto a entropia diferencial se desloca pelo logaritmo do jacobiano. A informação mútua de variáveis contínuas é a diferença $h(X)+h(Y)-h(X,Y)$ e permanece invariante sob reescalonamentos invertíveis separados de $X$ e $Y$.

## Dedução

Para $Y=aX$ com $a\ne0$, a substituição $y=ax$ fornece $f_Y(y)=f_X(y/a)/|a|$ e
$$h(Y)=-\int f_X(x)\log_2\frac{f_X(x)}{|a|}\,dx=h(X)+\log_2|a|.$$
Para uma variável uniforme em $[a,b]$, a densidade constante $1/(b-a)$ fornece $h=\log_2(b-a)$. Para um quantizador com passo $\Delta$, as massas das células satisfazem $p_k\approx f(x_k)\Delta$, de modo que $H(X^\Delta)\approx-\sum_k f(x_k)\Delta\log_2(f(x_k)\Delta)$ tende a $h(X)+\log_2(1/\Delta)$ quando $\Delta\to0$.

## Exemplo resolvido

Considere três variáveis contínuas. Uma variável uniforme em $[0,8]$ tem entropia diferencial
$$h=\log_2 8=3\text{ bits}.$$
Uma variável exponencial com média 2 tem $h=\log_2(2e)=1+\log_2 e=2{,}442695$ bits. Uma variável gaussiana com variância 4 tem
$$h=\tfrac12\log_2(2\pi e\cdot4)=\tfrac12\log_2(8\pi e)=3{,}047096\text{ bits}.$$
Se a variável uniforme em $[0,8]$ for reescalonada por $1/2$ para $[0,4]$, sua entropia diferencial cai em $\log_2 2=1$ bit, passando a 2 bits, exatamente como prevê a regra de escala. Esses valores mostram que a entropia diferencial não é simplesmente o logaritmo do tamanho do suporte nem da variância isoladamente.

## Contraexemplo

A entropia diferencial nem sempre é não negativa. Seja $X$ uniforme em $[0,1/2]$. Então $h(X)=\log_2(1/2)=-1$ bit, o que é perfeitamente válido, pois uma densidade pode exceder um e apenas diferenças de entropias diferenciais são invariantes sob mudanças de coordenadas com jacobiano unitário. Concluir que a entropia deve ser não negativa porque a entropia discreta é não negativa é falso para variáveis contínuas.

### Erro comum

Um erro comum é aplicar a fórmula discreta $-\sum p\log_2 p$ a uma densidade, tratando a integral como uma soma e esperando um resultado não negativo. Outro erro é comparar entropias diferenciais de variáveis medidas em unidades diferentes sem levar em conta o deslocamento $\log_2|a|$. A entropia contínua depende do sistema de coordenadas, enquanto a informação mútua não.

## Conceitos relacionados

Esta aula se baseia na entropia discreta e em integrais impróprias e leva à máxima entropia gaussiana, à quantização e à desigualdade da potência da entropia.
