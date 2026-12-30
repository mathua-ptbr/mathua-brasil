# Derivada de Lie e fluxos

A derivada de Lie mede a variação ao longo do fluxo de um campo vetorial. É a derivada direcional sobre funções, o colchete de Lie sobre campos vetoriais e é regida pela fórmula de Cartan sobre formas.

## Definição

Seja $X$ um campo vetorial suave em uma variedade $M$. Seu fluxo é a família local a um parâmetro de difeomorfismos $\varphi_t$ que satisfaz $\dot\varphi_t(p)=X(\varphi_t(p))$ e $\varphi_0(p)=p$. A derivada de Lie de uma função é $\mathcal L_Xf=X(f)$. Para campos vetoriais $Y$,
$$[X,Y](f)=X(Y(f))-Y(X(f)).$$
Para uma $k$-forma $\omega$,
$$(\mathcal L_X\omega)(X_1,\dots,X_k)=X(\omega(X_1,\dots,X_k))-\sum_{i=1}^k\omega(X_1,\dots,[X,X_i],\dots,X_k).$$
Um campo vetorial é completo se seu fluxo existe para todo $t\in\mathbb R$.

## Teorema e demonstração

**Teorema.** A fórmula mágica de Cartan afirma que
$$\mathcal L_X\omega=i_X\,d\omega+d(i_X\omega)$$
para toda forma diferencial $\omega$. A derivada de Lie comuta com $d$ e satisfaz $[\mathcal L_X,\mathcal L_Y]=\mathcal L_{[X,Y]}$. Em uma variedade compacta, todo campo vetorial suave é completo; em uma variedade não compacta, o suporte compacto garante a completude.

**Esboço da demonstração.** A existência e a unicidade locais dos fluxos decorrem do teorema de Picard-Lindelöf em uma carta coordenada, com dependência suave em relação ao ponto inicial. A naturalidade sob difeomorfismos identifica a derivada do fluxo de um campo vetorial com o comutador. Em coordenadas, a fórmula de Cartan decorre da regra de Leibniz para contrações e derivadas parciais; ambos os lados são naturais, logo a identidade é global. Em $M$ compacta, finitos intervalos locais de fluxo cobrem uma vizinhança de $\{0\}\times M$, permitindo a extensão a um tempo arbitrário.

## Exemplo resolvido

Em $\mathbb R^2$, sejam $X=x\partial_y-y\partial_x$ e $f(x,y)=x^2+y^2$. Então
$$\mathcal L_Xf=X(f)=x(2y)-y(2x)=0,$$
logo $f$ é constante ao longo das rotações. Para um exemplo de colchete, tomem $X=\partial_x$ e $Y=x\partial_y$. Então $[X,Y]f=f_{yx}+f_y+x f_{xy}-f_{xy}-x f_{xy}=f_y$, logo $[X,Y]=\partial_y$.

## Contraexemplo

Em $\mathbb R$, o campo vetorial $X(x)=x^2\partial_x$ tem fluxo $x(t)=x_0/(1-tx_0)$ partindo de $x_0$. Para $x_0>0$, a solução explode em $t=1/x_0$, logo $X$ não é completo. A compacidade ou o suporte compacto é uma hipótese genuína.

## Erros comuns

Não derive as componentes do vetor e chame o resultado de derivada de Lie; isso ignora a variação do referencial e não é invariante por coordenadas. Além disso, fluxos de campos não completos são apenas locais. Na fórmula de Cartan, a contração $i_X$ baixa o grau em uma unidade e os dois termos têm graus diferentes até que a derivada exterior seja aplicada.

## Conceitos relacionados

Baseia-se em aplicações tangentes e fluxos. É usada no teorema de Frobenius, na curvatura e nas equações de estrutura de Cartan em fibrados.
