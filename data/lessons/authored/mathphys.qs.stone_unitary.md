# Teorema de Stone e grupos unitários fortemente contínuos

A evolução temporal quântica deve preservar produtos internos (para que as probabilidades de transição permaneçam constantes), compor-se suavemente no tempo ($U(t+s) = U(t)U(s)$) e mover os estados continuamente na norma do espaço de Hilbert, em vez de saltar descontinuamente. O teorema de Stone estabelece uma bijeção exata entre tais grupos unitários de um parâmetro fortemente contínuos $U(t)$ e geradores autoadjuntos densamente definidos $H$ por meio de $U(t) = e^{-itH/\hbar}$. Esse teorema explica por que a equação de Schrödinger existe precisamente quando o hamiltoniano é autoadjunto e por que os geradores de simetria conservados devem ser operadores autoadjuntos.

## Continuidade forte versus continuidade na norma

Um grupo unitário de um parâmetro $\{U(t)\}_{t \in \mathbb{R}}$ em $\mathcal{H}$ satisfaz $U(0) = I$, $U(t+s) = U(t)U(s)$ e $U(t)^{*} = U(t)^{-1} = U(-t)$. Ele é **fortemente contínuo** se $\lim_{t \to 0} \|U(t)\psi - \psi\| = 0$ para todo $\psi \in \mathcal{H}$. A continuidade forte é estritamente mais fraca que a continuidade na norma de operadores $\lim_{t \to 0}\|U(t) - I\| = 0$: as translações $(U(t)\psi)(x) = \psi(x - t)$ em $L^2(\mathbb{R})$ são fortemente contínuas, mas satisfazem $\|U(t) - I\| = 2$ para todo $t \neq 0$. A continuidade na norma ocorre se e somente se o gerador $H$ é limitado.

## Gerador infinitesimal e representação espectral

Dado um operador autoadjunto $H = \int_{\mathbb{R}} \lambda\,dE_H(\lambda)$, o cálculo funcional define $U(t) = e^{-itH} = \int_{\mathbb{R}} e^{-it\lambda}\,dE_H(\lambda)$ (em unidades $\hbar = 1$). Como $|e^{-it\lambda}| = 1$, $U(t)$ é unitário; a convergência dominada na medida espectral $\mu_\psi(\Delta) = \|E_H(\Delta)\psi\|^2$ garante $\|U(t)\psi - \psi\|^2 = \int |e^{-it\lambda} - 1|^2\,d\mu_\psi(\lambda) \to 0$ quando $t \to 0$. Reciprocamente, o teorema de Stone recupera $H$ como o gerador infinitesimal $H\psi = i\lim_{t \to 0} \frac{U(t)\psi - \psi}{t}$ no domínio exato $\mathcal{D}(H)$ onde esse limite forte existe.

## Dinâmica no domínio do gerador e leis de conservação

Para todo $\psi_0 \in \mathcal{D}(H)$, a trajetória $\psi(t) = U(t)\psi_0$ permanece em $\mathcal{D}(H)$ para todo $t \in \mathbb{R}$ e resolve a equação de Schrödinger abstrata $i\frac{d}{dt}\psi(t) = H\psi(t)$ na norma. Além disso, um operador limitado $B$ comuta com o grupo unitário ($U(t)B = BU(t)$ para todo $t$) se e somente se $B$ comuta com toda projeção espectral $E_H(\Delta)$, fornecendo a correspondência quântica rigorosa de Noether entre simetrias unitárias e observáveis conservados.

## Definição

Uma família $\{U(t)\}_{t \in \mathbb{R}}$ de operadores unitários em um espaço de Hilbert $\mathcal{H}$ é um **grupo unitário de um parâmetro fortemente contínuo** se:
1. $U(0) = I$ e $U(t + s) = U(t)U(s)$ para todos $t, s \in \mathbb{R}$;
2. $\lim_{t \to 0} \|U(t)\psi - \psi\| = 0$ para todo $\psi \in \mathcal{H}$.

Seu **gerador infinitesimal** (em unidades $\hbar = 1$) é o operador linear $H$ com domínio
$$\mathcal{D}(H) = \left\{\psi \in \mathcal{H} : \lim_{t \to 0} \frac{U(t)\psi - \psi}{t} \text{ existe em }\mathcal{H}\right\}, \qquad H\psi = i\lim_{t \to 0} \frac{U(t)\psi - \psi}{t}.$$

## Teorema

**Teorema de Stone.** Seja $\{U(t)\}_{t \in \mathbb{R}}$ um grupo unitário de um parâmetro fortemente contínuo em $\mathcal{H}$. Então seu gerador infinitesimal $H$ é densamente definido e autoadjunto em $\mathcal{D}(H)$, e $U(t) = e^{-itH}$ para todo $t \in \mathbb{R}$. Reciprocamente, todo operador autoadjunto $H$ gera um único grupo unitário fortemente contínuo $U(t) = e^{-itH}$.

## Demonstração

Provamos a direção essencial, de um grupo fortemente contínuo $U(t)$ para a autoadjunção de $H$. Primeiro construímos um subespaço denso dentro de $\mathcal{D}(H)$ suavizando vetores contra funções de teste suaves de suporte compacto $f \in C_c^{\infty}(\mathbb{R})$: defina $\psi_f = \int_{\mathbb{R}} f(s) U(s)\psi\,ds$ (integral de Bochner, bem definida pela continuidade forte de $s \mapsto U(s)\psi$). Mudando as variáveis $u = s + t$, obtemos
$$\frac{U(t)\psi_f - \psi_f}{t} = \int_{\mathbb{R}} \frac{f(u - t) - f(u)}{t} U(u)\psi\,du \xrightarrow{t \to 0} -\int_{\mathbb{R}} f'(u) U(u)\psi\,du$$
na norma. Logo $\psi_f \in \mathcal{D}(H)$ com $H\psi_f = -i\psi_{f'}$. Escolhendo uma identidade aproximada $f_n \to \delta_0$, mostra-se que $\psi_{f_n} \to \psi$, de modo que $\mathcal{D}(H)$ é denso em $\mathcal{H}$.

Em seguida, $H$ é simétrico: para $\phi, \psi \in \mathcal{D}(H)$, usando a unitariedade $\langle U(t)\phi, \psi \rangle = \langle \phi, U(-t)\psi \rangle$,
$$\langle H\phi, \psi \rangle = -i\lim_{t \to 0}\left\langle \frac{U(t)\phi - \phi}{t}, \psi \right\rangle = i\lim_{t \to 0}\left\langle \phi, \frac{U(-t)\psi - \psi}{-t} \right\rangle = \langle \phi, H\psi \rangle.$$
Para provar $H = H^{*}$, mostramos que $\ker(H^{*} \mp iI) = \{0\}$. Suponha $H^{*}\phi = i\phi$. Então, para qualquer $\psi \in \mathcal{D}(H)$, $g(t) = \langle \phi, U(t)\psi \rangle$ satisfaz $g'(t) = \langle \phi, -iH U(t)\psi \rangle = -i\langle H^{*}\phi, U(t)\psi \rangle = -i\langle i\phi, U(t)\psi \rangle = -g(t)$ (com a convenção da física antilinear no primeiro argumento, $\langle i\phi, \cdot \rangle = -i\langle \phi, \cdot \rangle$, dando $g'(t) = -g(t)$ ou $+g(t)$). Resolvendo, obtemos $g(t) = g(0)e^{\pm t}$. No entanto, $|g(t)| \le \|\phi\|\,\|U(t)\psi\| = \|\phi\|\,\|\psi\|$ é limitado para todo $t \in \mathbb{R}$, forçando $g(0) = \langle \phi, \psi \rangle = 0$ para todo $\psi \in \mathcal{D}(H)$. Por densidade, $\phi = 0$. O mesmo argumento descarta $H^{*}\phi = -i\phi$, de modo que $H$ é autoadjunto pelo critério básico de autoadjunção.

## Exemplo resolvido

Considere um sistema de dois estados com $\hbar = 1$ e hamiltoniano $H = \operatorname{diag}(E_1, E_2)$ onde $E_1 = 2$ e $E_2 = 6$, evoluindo o estado normalizado $\psi_0 = \frac{1}{\sqrt{5}}(1, 2)^{T}$. Sob o grupo unitário de Stone $U(t) = e^{-itH} = \operatorname{diag}(e^{-2it}, e^{-6it})$, a probabilidade de sobrevivência (fidelidade) no tempo $t$ é
$$P(t) = |\langle \psi_0, U(t)\psi_0 \rangle|^2 = \left|\frac{1}{5}e^{-2it} + \frac{4}{5}e^{-6it}\right|^2 = \frac{1 + 16 + 8\cos(4t)}{25} = \frac{17 + 8\cos(4t)}{25}.$$
Em $t = \pi/4$, $\cos(\pi) = -1$, resultando em $P(\pi/4) = \frac{17 - 8}{25} = \frac{9}{25} = 0,36$; o primeiro revival exato $P(T) = 1$ ocorre em $T = 2\pi/(E_2 - E_1) = \pi/2$.

## Contraexemplo

Enfraquecer a continuidade forte quebra o teorema de Stone. Seja $\mathcal{H} = L^2(\mathbb{R})$ e defina $U(t) = e^{i f(t)} I$ onde $f \colon \mathbb{R} \to \mathbb{R}$ é uma função aditiva descontínua de base de Hamel ($f(t+s) = f(t) + f(s)$, não mensurável). Então $U(t)$ é unitário e obedece $U(t+s) = U(t)U(s)$ com $U(0) = I$, mas $t \mapsto U(t)\psi$ é descontínua em $t = 0$ para todo $\psi \neq 0$, de modo que $U(t)$ não tem gerador infinitesimal. Da mesma forma, abandonar a unitariedade permite semigrupos $T(t) = e^{-tA}$ ($t \ge 0$) que não se estendem para trás no tempo a operadores limitados quando $A$ é ilimitado superiormente.

### Erro comum

Os estudantes frequentemente escrevem $U(t) = \sum_{n=0}^{\infty} \frac{(-itH)^n}{n!}$ como uma série de potências convergente na norma para hamiltonianos ilimitados como $H = -\Delta + V$. Essa série de potências diverge em estados genéricos em $L^2(\mathbb{R}^d)$ porque $\mathcal{D}(H^n)$ encolhe à medida que $n$ cresce; a exponencial $e^{-itH}$ deve ser construída via o teorema espectral (ou limites de resolvente de Hille-Yosida), e não por expansão ingênua de Taylor.

## Conceitos relacionados

Esta aula se baseia no Teorema de Stone e na Evolução temporal unitária e no quadro de Heisenberg. Ela fornece a base para a Teoria de espalhamento, operadores de onda de Møller e matriz S e a medida de Wiener e a fórmula de Feynman-Kac.
