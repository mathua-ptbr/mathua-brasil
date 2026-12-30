# Conexões de Ehresmann em fibrados principais

Uma conexão em um fibrado principal decompõe vetores tangentes em partes vertical e horizontal e define o transporte paralelo. Localmente, ela é descrita por uma 1-forma com valores na álgebra de Lie, com uma lei de transformação de calibre não homogênea.

## Definição

Seja $\pi:P\to M$ um $G$-fibrado principal com álgebra de Lie $\mathfrak g$. O subfibrado vertical é $V=\ker d\pi\subset TP $. Uma conexão de Ehresmann é uma distribuição suave $H\subset TP$ tal que $TP=V\oplus H$ e $H$ é invariante sob a ação à direita de $G$. Equivalentemente, existe uma 1-forma de conexão $\omega\in\Omega^1(P;\mathfrak g)$ satisfazendo
$$\omega(A^*)=A,\qquad R_g^*\omega=\operatorname{Ad}_{g^{-1}}\omega,$$
onde $A^*$ é o campo vetorial vertical fundamental gerado por $A\in\mathfrak g$. Em uma trivialização local $U\times G$, o pullback de $\omega$ para $U$ é o potencial de calibre $A_\alpha\in\Omega^1(U;\mathfrak g)$; sob uma mudança de trivialização $g_{\beta\alpha}:U_\alpha\cap U_\beta\to G$,
$$A_\beta=g_{\beta\alpha}^{-1}A_\alpha g_{\beta\alpha}+g_{\beta\alpha}^{-1}dg_{\beta\alpha}.$$

## Teorema e demonstração

**Teorema.** Uma conexão principal é equivalente a uma decomposição $G$-equivariante $TP=V\oplus H$, e a distribuição horizontal tem dimensão $\dim M$ em cada ponto. Dada uma curva suave por partes $\gamma$ em $M$ e um ponto $p\in\pi^{-1}(\gamma(0))$, existe um único levantamento horizontal $\tilde\gamma$ começando em $p$, e o ponto final depende suavemente de $p$ e linearmente das coordenadas da fibra em fibrados associados. A 1-forma de conexão tem $\dim M\cdot\dim\mathfrak g$ componentes escalares locais em uma carta da base.

**Esboço da demonstração.** Em cada $p\in P$, $d\pi_p$ leva $T_pP$ sobre $T_{\pi(p)}M$ com núcleo $V_p\cong\mathfrak g$. Um complemento horizontal $H_p$ projeta-se isomorficamente sobre o espaço tangente da base, de modo que sua dimensão é igual a $\dim M$. A forma de conexão é definida por $\omega_p(v)=A$ quando a componente vertical de $v$ é o campo fundamental $A^*_p$ e zero em $H_p$; a equivariância decorre da definição dos campos fundamentais. Dada uma curva $\gamma$, o levantamento horizontal resolve a EDO determinada pela exigência de que $\tilde\gamma'(t)\in H$ e $\pi\circ\tilde\gamma=\gamma$. A existência e a unicidade locais decorrem da suavidade da projeção ao longo de $H$. Como $A_\alpha$ é uma 1-forma com valores em $\mathfrak g$ sobre uma base $n$-dimensional, seus coeficientes coordenados são $n$ componentes de covetores, cada um assumindo valores em uma álgebra de Lie de dimensão $\dim\mathfrak g$, o que dá $n\cdot\dim\mathfrak g$ funções escalares.

## Exemplo resolvido

Para o fibrado de referenciais ortonormais de uma 2-variedade riemanniana, o espaço total tem dimensão $2+1=3$ e a fibra vertical tem dimensão 1; uma conexão principal tem, portanto, uma distribuição horizontal de posto 2. Em uma carta da base, a 1-forma de conexão é uma 1-forma com valores em $\mathfrak{so}(2)$ com $2\cdot1=2$ funções componentes escalares. Para uma conexão de posto um ao longo de uma reta com coeficiente $A=3$, um valor de seção $s=4$ e derivada ordinária $s'=5$, a derivada covariante é
$$\nabla s=s'+As=5+3\cdot4=17.$$

## Contraexemplo

Uma escolha arbitrária de complemento ao subespaço vertical em cada ponto não precisa definir uma conexão principal: ela deve ser invariante sob a ação à direita de $G$. Por exemplo, um complemento dependente do ponto que não é preservado por $G$ falha na condição de equivariância, e o transporte paralelo associado não respeita a estrutura do fibrado. Além disso, os coeficientes de conexão $A_\alpha$ não são componentes de um tensor: sob uma mudança de carta, eles adquirem o termo não homogêneo $g^{-1}dg$, de modo que não podem se anular em toda carta, a menos que a conexão seja trivial em um sentido adequado.

## Erros conceituais comuns

A 1-forma de conexão é uma forma com valores na álgebra de Lie sobre o espaço total $P$, não um tensor sobre a base; seus potenciais de calibre locais se transformam com um termo derivativo não homogêneo. A distribuição horizontal é complementar ao espaço vertical e tem a dimensão da base, não a dimensão total. Além disso, um levantamento horizontal depende do caminho, a menos que a conexão seja plana e a homotopia do caminho seja trivial.

## Conceitos relacionados

Baseia-se em fibrados principais e aplicações tangentes. Conduz a formas de curvatura, holonomia, teoria de calibre e teoria de Chern-Weil.
