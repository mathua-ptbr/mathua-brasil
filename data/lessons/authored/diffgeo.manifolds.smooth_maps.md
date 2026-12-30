# Aplicações suaves e difeomorfismos

Aplicações suaves são os morfismos das variedades diferenciáveis, e os difeomorfismos são seus isomorfismos. A diferencial carrega a informação local de primeira ordem e a regra da cadeia controla as composições.

## Definição

Sejam $M^m$ e $N^n$ variedades diferenciáveis. Uma aplicação $f:M\to N$ é suave se, para todo $p\in M$, existem cartas $(U,\varphi)$ em torno de $p$ e $(V,\psi)$ em torno de $f(p)$ com $f(U)\subseteq V$ tais que $\psi\circ f\circ\varphi^{-1}:\varphi(U)\cap f^{-1}(V)\to\psi(V)$ é suave. Um difeomorfismo é uma bijeção suave com inversa suave. Uma diferencial invertível em todo ponto torna $f$ um difeomorfismo local; um difeomorfismo global também exige bijetividade.

## Teorema e demonstração

**Teorema.** Para aplicações suaves $f:M\to N$ e $g:N\to P$,
$$d(g\circ f)_p=dg_{f(p)}\circ df_p.$$
Se $f$ é um difeomorfismo, então $df_p$ é um isomorfismo para todo $p$; se $df_p$ é invertível em $p$, então $f$ se restringe a um difeomorfismo local próximo de $p$.

**Esboço da demonstração.** Em cartas, a derivada de uma composição é o produto das matrizes jacobianas, o que fornece a regra da cadeia. Se $f^{-1}$ é suave, então $d(f^{-1})_{f(p)}\circ df_p=I$. Se $df_p$ é invertível, a aplicação em coordenadas tem jacobiano invertível, logo $m=n$ e o teorema da função inversa fornece uma inversa local suave.

## Exemplo resolvido

Defina $F:\mathbb R^2\to\mathbb R^2$ por $F(x,y)=(e^x\cos y,e^x\sin y)$. Seu jacobiano é
$$DF(x,y)=\begin{pmatrix}e^x\cos y&-e^x\sin y\\e^x\sin y&e^x\cos y\end{pmatrix}.$$
O determinante é $e^{2x}(\cos^2y+\sin^2y)=e^{2x}>0$. Em $(0,0)$ o determinante é 1, logo $F$ é um difeomorfismo local próximo de todo ponto. Não é um difeomorfismo global porque $F(x,y+2\pi)=F(x,y)$.

## Contraexemplo

A aplicação $f(x)=x^3$ em $\mathbb R$ é suave e bijetora, mas $f'(0)=0$ e a inversa $f^{-1}(y)=y^{1/3}$ não é diferenciável em 0. Assim, uma bijeção suave não precisa ser um difeomorfismo.

## Erros comuns

A bijetividade por si só não garante um difeomorfismo; a inversa precisa ser suave. Além disso, a invertibilidade de uma única diferencial fornece apenas um difeomorfismo local. O exemplo da aplicação exponencial é localmente invertível em todo ponto, porém periódica e não globalmente injetora.

## Conceitos relacionados

Baseia-se em atlas suaves e aplicações de transição. Prepara aplicações tangentes e diferenciais e é usado em imersões e submersões.
