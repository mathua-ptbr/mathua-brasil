# Informação de Fisher e a identidade de de Bruijn

A informação de Fisher mede a sensibilidade de uma densidade a um pequeno deslocamento de localização. A identidade de de Bruijn relaciona sua esperança ao longo de um fluxo de suavização gaussiana com a derivada da entropia diferencial, ligando a teoria da estimação à teoria da informação.

## Informação de Fisher para localização e escala

Para uma família de densidades $f(x-\theta)$ indexada por um parâmetro de localização $\theta$ e satisfazendo condições de regularidade padrão, a informação de Fisher para localização é
$$J(X)=\int_{\mathbb R}\frac{(f'(x))^2}{f(x)}\,dx=\mathbb E\left[\left(\frac{\partial}{\partial x}\log f(X)\right)^2\right].$$
Para uma gaussiana $N(\mu,\sigma^2)$, a diferenciação direta de $\log f$ fornece $J=1/\sigma^2$. Para uma densidade de Laplace com escala $b$, o escore é $-\mathrm{sign}(x)/b$ longe de zero e $J=1/b^2$. A informação de Fisher é invariante por translação, escala como $J(aX)=J(X)/a^2$ e, em geral, não é determinada apenas pela variância.

## A identidade de de Bruijn

Seja $Z$ uma variável gaussiana padrão independente de $X$ e seja $X_t=X+\sqrt t\,Z$ para $t>0$. Em logaritmos naturais, a entropia $h(X_t)$ é diferenciável em $t$ e a identidade de de Bruijn afirma que
$$\frac{d}{dt}h(X_t)=\frac12 J(X_t).$$
Para uma gaussiana $X$ com variância $v$, $X_t$ é gaussiana com variância $v+t$, de modo que $h(X_t)=\tfrac12\ln(2\pi e(v+t))$ e a derivada é $\frac{1}{2(v+t)}$, coincidindo com $\frac12 J(X_t)=\frac{1}{2(v+t)}$. Em bits, a derivada da entropia é dividida por $\ln 2$. Equivalentemente, a potência de entropia $N(X_t)$ satisfaz $\frac{d}{dt}N(X_t)=N(X_t)J(X_t)$ na parametrização do fluxo gaussiano.

## Relação com a potência de entropia e a variância do escore

A identidade mostra que adicionar um pequeno ruído gaussiano aumenta a entropia a uma taxa igual à metade da informação de Fisher, que é a variância do escore. Combinando-a com a desigualdade da informação de Fisher sob convolução, obtém-se a desigualdade da potência de entropia. Para estimar um parâmetro de localização a partir de uma observação, o limite de Cramér-Rao afirma que qualquer estimador não viesado tem variância de pelo menos $1/J(X)$, com igualdade para famílias exponenciais e modelos gaussianos de localização. Isso conecta a informação de Fisher tanto à eficiência estatística quanto à entropia diferencial.

## Dedução

Diferencie $h(X_t)=-\int f_t\log f_t\,dx$ para o fluxo gaussiano $X_t=X+\sqrt t Z$ usando a equação do calor $\partial_t f_t=\tfrac12 f_t''$. A integração por partes fornece
$$\frac{d}{dt}h(X_t)=-\frac12\int f_t''\log f_t\,dx=\frac12\int\frac{(f_t')^2}{f_t}\,dx=\frac12 J(X_t)$$
em logaritmos naturais. Para uma gaussiana de variância $v$, $h(X_t)=\tfrac12\ln(2\pi e(v+t))$ tem derivada $1/(2(v+t))$, coincidindo com $\tfrac12 J(X_t)$.

## Exemplo resolvido

Tome uma variável gaussiana com variância $v=4$ e adicione ruído gaussiano independente de variância $t=5$. A variável suavizada $X_t$ tem variância $4+5=9$, de modo que sua informação de Fisher é $J(X_t)=1/9\approx 0,111111$. Pela identidade de de Bruijn, a derivada de sua entropia diferencial em nats é
$$\frac{d}{dt}h(X_t)=\frac12 J(X_t)=\frac12\cdot\frac19=\frac1{18}\approx 0,055556\text{ nats por unidade de variância}.$$
Para uma variável de Laplace com escala $b=3$, a informação de Fisher é $J=1/b^2=1/9$, o mesmo valor numérico da gaussiana de variância 9, ilustrando que a informação de Fisher pode coincidir entre famílias distintas. O correspondente limite inferior de Cramér-Rao para a variância na estimação de localização é $1/J=9$.

## Contraexemplo

A informação de Fisher não é uma função apenas da variância. Compare uma gaussiana com variância 4 e uma variável de Laplace com a mesma variância 4. A gaussiana tem $J=1/4=0,25$. A variância da Laplace é $2b^2$, de modo que igualar a variância 4 exige $b=\sqrt2$ e fornece $J=1/b^2=1/2$. A Laplace tem o dobro da informação de Fisher da gaussiana na mesma variância, então um estimador de localização para a família de Laplace pode atingir um limite inferior de Cramér-Rao menor do que para a família gaussiana.

### Erro comum

Um erro comum é calcular a derivada da entropia em bits sem dividir por $\ln 2$, ou aplicar a identidade de de Bruijn com $J$ avaliada no $X$ original em vez do $X_t$ suavizado. Outro erro é supor que $J(X)=1/\mathrm{Var}(X)$ para toda distribuição; essa identidade é específica da família gaussiana.

## Conceitos relacionados

Esta aula se baseia na entropia diferencial e na desigualdade da potência de entropia e se conecta ao limite de Cramér-Rao e à estimação por máxima entropia.
