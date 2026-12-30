# Emaranhamento quântico e desigualdades de Bell

Em 1935, Einstein, Podolsky e Rosen argumentaram que a mecânica quântica deve ser incompleta porque medir uma partícula de um par emaranhado determina instantaneamente o estado do parceiro distante. Em 1964, John Bell provou que QUALQUER modelo local realista de variáveis ocultas obedece a limites quantitativos de correlação — as desigualdades de Bell — que a mecânica quântica viola. Experimentos de Bell de precisão violam consistentemente o limite de Clauser-Horne-Shimony-Holt (CHSH) $|S| \le 2$, atingindo o limite quântico de Tsirelson $2\sqrt{2} \approx 2{,}828$ e fundando a criptografia quântica e a informação quântica.

## Estados produto separáveis versus estados de Bell emaranhados

Um estado puro de dois qubits normalizado $|\Psi\rangle = \sum_{i,j \in \{0,1\}} c_{ij}|ij\rangle$ é separável ($|\alpha\rangle_A\otimes|\beta\rangle_B$) se, e somente se, $c_{00}c_{11} - c_{01}c_{10} = 0$. A concorrência $C = 2|c_{00}c_{11} - c_{01}c_{10}| \in [0, 1]$ atinge 1 para os quatro estados de Bell maximamente emaranhados $|\Phi^\pm\rangle = \frac{1}{\sqrt{2}}(|00\rangle \pm |11\rangle)$ e $|\Psi^\pm\rangle = \frac{1}{\sqrt{2}}(|01\rangle \pm |10\rangle)$.

## Correlações de spin do singleto e matrizes densidade reduzidas

Para o singleto de spin $|\Psi^-\rangle = \frac{1}{\sqrt{2}}(|\uparrow\downarrow\rangle - |\downarrow\uparrow\rangle)$ medido ao longo dos eixos $\hat{\mathbf{a}}, \hat{\mathbf{b}}$ separados pelo ângulo $\theta$, a correlação de spin é $E(\hat{\mathbf{a}}, \hat{\mathbf{b}}) = -\hat{\mathbf{a}}\cdot\hat{\mathbf{b}} = -\cos\theta$. Tomar o traço parcial sobre Bob deixa $\rho_A = \mathrm{Tr}_B(|\Psi^-\rangle\langle\Psi^-|) = \frac{1}{2}I$ (pureza $\mathrm{Tr}(\rho_A^2) = \frac{1}{2}$), mantendo as probabilidades marginais de Alice em $50/50$ independentemente da configuração de Bob.

## Desigualdade CHSH e limite quântico de Tsirelson

Com resultados $A, A', B, B' \in \{+1, -1\}$, defina $S = E(\hat{\mathbf{a}}, \hat{\mathbf{b}}) - E(\hat{\mathbf{a}}, \hat{\mathbf{b}}') + E(\hat{\mathbf{a}}', \hat{\mathbf{b}}) + E(\hat{\mathbf{a}}', \hat{\mathbf{b}}')$. Toda teoria local de variáveis ocultas (LHV) satisfaz $|S| \le 2$; a mecânica quântica atinge $|S| = 2\sqrt{2} \approx 2{,}828$ em ângulos coplanares $(0^\circ, 45^\circ, 90^\circ, 135^\circ)$.

## Definição

Para $|\Psi\rangle = \sum c_{ij}|ij\rangle$ normalizado, a concorrência é $C = 2|c_{00}c_{11} - c_{01}c_{10}|$ e $(\rho_A)_{ik} = \sum_j c_{ij}c_{kj}^*$. Para o singleto $|\Psi^-\rangle$ em ângulo relativo $\theta$:
$$E(\hat{\mathbf{a}}, \hat{\mathbf{b}}) = -\cos\theta, \qquad P_{\text{same}} = \sin^2\!\left(\frac{\theta}{2}\right), \qquad P_{\text{opp}} = \cos^2\!\left(\frac{\theta}{2}\right), \qquad |S|_{\text{LHV}} \le 2 < |S|_{\text{QM}} \le 2\sqrt{2}.$$

## Dedução

Em qualquer modelo LHV com $A, A', B, B' \in \{\pm 1\}$ pré-atribuídos, $s(\lambda) = A(B - B') + A'(B + B')$ é sempre igual a $\pm 2$ (ou $B = B'$ ou $B = -B'$), de modo que a média fornece $|S| \le 2$. Para o singleto quântico $|\Psi^-\rangle$ com $\hat{\mathbf{a}} = \hat{\mathbf{z}}$, $+1$ (prob. $\frac{1}{2}$) colapsa Bob para $|\downarrow\rangle$ ($\langle\hat{\mathbf{b}}\cdot\boldsymbol{\sigma}\rangle = -\cos\theta$) e $-1$ colapsa Bob para $|\uparrow\rangle$ ($+\cos\theta$), resultando em $E(\hat{\mathbf{a}}, \hat{\mathbf{b}}) = -\cos\theta$. Os ângulos coplanares $0^\circ, 45^\circ, 90^\circ, 135^\circ$ fornecem $S = -4(\sqrt{2}/2) = -2\sqrt{2}$, logo $|S| = 2\sqrt{2} \approx 2{,}828 > 2$.

## Exemplo resolvido

Calcule (a) a concorrência $C$ e a pureza $\mathrm{Tr}(\rho_A^2)$ para $|\Psi\rangle = \frac{3}{5}|00\rangle + \frac{4}{5}|11\rangle$ e (b) $|S|$ do singleto nos ângulos coplanares $0^\circ, 60^\circ, 120^\circ, 180^\circ$.

1. $C = 2(0{,}6)(0{,}8) = 0{,}96$; $\rho_A = \mathrm{diag}(0{,}36, 0{,}64)$ tem pureza $0{,}36^2 + 0{,}64^2 = 0{,}5392 < 1$.
2. $E = -0{,}5, +1{,}0, -0{,}5, -0{,}5 \implies S = -0{,}5 - 1{,}0 - 0{,}5 - 0{,}5 = -2{,}5 \implies |S| = 2{,}50 > 2$.

## Casos limites e validade

Estados separáveis ($C = 0$) têm $\rho_A$ puro ($\mathrm{Tr}(\rho_A^2) = 1$) e obedecem $|S| \le 2$. Estados de Werner com ruído $\rho_W = p|\Psi^-\rangle\langle\Psi^-| + \frac{1-p}{4}I$ fornecem $|S_{\max}| = 2\sqrt{2}\,p$, violando a CHSH apenas para $p > 1/\sqrt{2} \approx 0{,}7071$. Como $\rho_A$ não depende da configuração de Bob, não ocorre sinalização mais rápida que a luz.

### Erro comum

Um equívoco comum afirma que medir um spin emaranhado permite a Bob enviar um bit instantaneamente para Alice. Os resultados de Alice permanecem aleatórios $50/50$ para qualquer eixo que Bob escolha; as correlações surgem apenas quando ambos comparam os registros classicamente.

## Conceitos relacionados

Esta aula se baseia em Quantização de Stern-Gerlach e medição sequencial e em Adição de momento angular e série de Clebsch-Gordan.
