# Métrica de Kerr em rotação, ergosfera e arrasto de referenciais

Buracos negros astrofísicos carregam momento angular $J$, o que quebra a simetria esférica reduzindo-a à simetria axial e altera drasticamente a geometria do espaço-tempo. A solução exata de vácuo de Roy Kerr, de 1963, depende de apenas dois parâmetros — a massa $M$ e o parâmetro de rotação $a = J/M$ (com $G = c = 1$) — e introduz um termo cruzado $g_{t\phi} \neq 0$ que arrasta os referenciais inerciais em torno do eixo de rotação (**arrasto de referenciais**). Entre o horizonte de eventos externo $r_+ = M + \sqrt{M^2 - a^2}$ e o **limite estático** externo $r_{\mathrm{erg}}(\theta) = M + \sqrt{M^2 - a^2\cos^2\theta}$ situa-se a **ergosfera**, uma região fora do horizonte onde nenhum observador pode permanecer estacionário em relação a estrelas distantes e onde o processo de Penrose pode extrair energia rotacional diretamente do buraco negro!

## Métrica de Boyer-Lindquist e horizontes interno/externo

Nas coordenadas de Boyer-Lindquist $(t, r, \theta, \phi)$ com $G = c = 1$ e assinatura $(-, +, +, +)$, defina $\Sigma = r^2 + a^2\cos^2\theta$ e $\Delta = r^2 - 2Mr + a^2$. O elemento de linha de Kerr é
$$ds^2 = -\left(1 - \frac{2Mr}{\Sigma}\right)dt^2 - \frac{4Mar\sin^2\theta}{\Sigma}\,dt\,d\phi + \frac{\Sigma}{\Delta}dr^2 + \Sigma\,d\theta^2 + \left(r^2 + a^2 + \frac{2Ma^2 r\sin^2\theta}{\Sigma}\right)\sin^2\theta\,d\phi^2.$$
Quando $0 \le |a| \le M$, a equação $\Delta(r) = 0$ tem duas raízes reais: o **horizonte de eventos externo** $r_+ = M + \sqrt{M^2 - a^2}$ e o **horizonte de Cauchy interno** $r_- = M - \sqrt{M^2 - a^2}$ (note que $r_+ + r_- = 2M$ e $r_+ r_- = a^2$!). Tomando $a = 0$ recupera-se Schwarzschild ($r_+ = 2M, r_- = 0$); tomando $|a| = M$ obtém-se um buraco negro de Kerr **extremal** ($r_+ = r_- = M$).

## Ergosfera, limite estático e arrasto de referenciais

Diferentemente de Schwarzschild, o vetor de Killing estacionário $\xi = \partial_t$ torna-se **tipo espaço** ($g_{tt} > 0$) ANTES de atingir o horizonte de eventos! Impondo $g_{tt} = -(1 - 2Mr/\Sigma) = 0$ obtém-se $r^2 - 2Mr + a^2\cos^2\theta = 0$, cuja raiz externa é o **limite estático** $r_{\mathrm{erg}}(\theta) = M + \sqrt{M^2 - a^2\cos^2\theta}$. Nos polos ($\theta = 0, \pi$), $r_{\mathrm{erg}} = r_+$; no equador ($\theta = \pi/2$), $r_{\mathrm{erg}} = 2M > r_+$ (para $a \neq 0$). Dentro da **ergosfera** $r_+ < r < r_{\mathrm{erg}}(\theta)$, toda linha de universo tipo tempo dirigida para o futuro DEVE corrotacionar com o buraco negro! Um observador de momento angular nulo (ZAMO, $L = p_\phi = 0$) é arrastado à exata **velocidade angular de arrasto de referenciais** $\omega(r, \theta) = -\frac{g_{t\phi}}{g_{\phi\phi}}$, que tende à constante **velocidade angular do horizonte** $\Omega_H = \frac{a}{2Mr_+} = \frac{a}{r_+^2 + a^2}$ quando $r \to r_+$.

## Processo de Penrose e limite da massa irredutível

Como $\xi = \partial_t$ é tipo espaço dentro da ergosfera, uma partícula dentro de $r_+ < r < r_{\mathrm{erg}}$ pode ter **energia de Killing negativa** $E = -p_\mu\xi^\mu < 0$ enquanto ainda se move para frente no tempo! No processo de Penrose, dividir um corpo dentro da ergosfera de modo que um fragmento com $E_1 < 0$ caia através de $r_+$ permite que o fragmento que escapa emerja com $E_2 = E_0 - E_1 > E_0$, minerando a energia de rotação do buraco negro. O teorema da área de Hawking ($A = 8\pi M r_+ = 4\pi(r_+^2 + a^2)$ nunca diminui) limita a energia extraível por meio da **massa irredutível** $M_{\mathrm{irr}} = \sqrt{\frac{A}{16\pi}} = \sqrt{\frac{M r_+}{2}}$: mesmo para um buraco negro de Kerr extremal ($a = M$), no máximo $1 - \frac{1}{\sqrt{2}} \approx 29,29\%$ de $M$ pode ser extraído!

## Definição

O **espaço-tempo de Kerr** de massa $M > 0$ e parâmetro de rotação $a = J/M$ ($|a| \le M$, $G = c = 1$) é a métrica de vácuo estacionária e axisimétrica em coordenadas de Boyer-Lindquist com $\Delta = r^2 - 2Mr + a^2$ e $\Sigma = r^2 + a^2\cos^2\theta$. Seu **horizonte de eventos** é $r_+ = M + \sqrt{M^2 - a^2}$, sua **ergosfera** é a região $r_+ < r < M + \sqrt{M^2 - a^2\cos^2\theta}$, sua **velocidade angular do horizonte** é $\Omega_H = \frac{a}{2Mr_+}$ e sua **área do horizonte** é $A_H = 8\pi M r_+$.

## Teorema

**Arrasto de referenciais, rigidez do horizonte e limite de área de Penrose.** Para um buraco negro de Kerr sub-extremal ou extremal ($0 \le a \le M$):
1. Todo observador de momento angular nulo ($p_\phi = 0$) gira com velocidade angular $\frac{d\phi}{dt} = \omega(r, \theta) = -\frac{g_{t\phi}}{g_{\phi\phi}}$, que é independente de $\theta$ no horizonte e é igual a $\Omega_H = \frac{a}{r_+^2 + a^2} = \frac{a}{2Mr_+}$.
2. A combinação linear $\chi = \partial_t + \Omega_H \partial_\phi$ é um campo vetorial de Killing que é **nulo** no horizonte $r = r_+$.
3. Qualquer processo clássico que deposite energia $\delta M$ e momento angular $\delta J$ no buraco negro, preservando a orientação para o futuro, satisfaz $\delta M \ge \Omega_H \delta J$, o que é equivalente à não diminuição da área do horizonte $\delta A_H \ge 0$ e da massa irredutível $\delta M_{\mathrm{irr}} \ge 0$.

## Demonstração

Para (1), um ZAMO tem momento de Killing axial nulo $p_\phi = g_{\phi t}\dot{t} + g_{\phi\phi}\dot{\phi} = 0$. Dividindo por $\dot{t} > 0$ obtém-se imediatamente
$$\omega(r, \theta) = \frac{d\phi}{dt} = -\frac{g_{t\phi}}{g_{\phi\phi}} = \frac{2Mar}{(r^2 + a^2)\Sigma + 2Ma^2 r\sin^2\theta}.$$
No horizonte $r = r_+$, temos $r_+^2 + a^2 = 2Mr_+$ (já que $\Delta(r_+) = 0$). Substituindo $2Mr_+ = r_+^2 + a^2$ no denominador obtém-se
$$(r_+^2 + a^2)\Sigma + (r_+^2 + a^2)a^2\sin^2\theta = (r_+^2 + a^2)\bigl(r_+^2 + a^2\cos^2\theta + a^2\sin^2\theta\bigr) = (r_+^2 + a^2)^2.$$
Enquanto isso, o numerador é $a(r_+^2 + a^2)$, logo $\omega(r_+, \theta) = \frac{a}{r_+^2 + a^2} = \frac{a}{2Mr_+} = \Omega_H$, independente de $\theta$!

Para (2), calcule $g(\chi, \chi) = g_{tt} + 2\Omega_H g_{t\phi} + \Omega_H^2 g_{\phi\phi}$ usando $g_{t\phi} = -\omega g_{\phi\phi}$: em $r = r_+$, $\omega = \Omega_H$, logo $g(\chi, \chi) = g_{tt} - \frac{g_{t\phi}^2}{g_{\phi\phi}} = \frac{g_{tt}g_{\phi\phi} - g_{t\phi}^2}{g_{\phi\phi}}$. Uma verificação algébrica direta da métrica de Kerr fornece a identidade exata $g_{tt}g_{\phi\phi} - g_{t\phi}^2 = -\Delta\sin^2\theta$, que se anula identicamente em $\Delta(r_+) = 0$! Portanto $\chi$ é nulo em todo o horizonte de eventos (um horizonte de Killing).

Para (3), qualquer partícula que cruza $r = r_+$ tem um quadrimomento causal dirigido para o futuro $p^\mu$, enquanto $\chi^\mu$ é nulo e dirigido para o futuro em $r = r_+$; portanto $-p_\mu \chi^\mu \ge 0$. Substituindo $E = -p_t = \delta M$ e $L = p_\phi = \delta J$ obtém-se
$$0 \le -p_\mu(\partial_t^\mu + \Omega_H\partial_\phi^\mu) = \delta M - \Omega_H\delta J \implies \delta M \ge \Omega_H\delta J.$$
Agora derive $M_{\mathrm{irr}}^2 = \frac{1}{2}M r_+ = \frac{1}{2}\bigl(M^2 + \sqrt{M^4 - J^2}\bigr)$:
$$\delta(M_{\mathrm{irr}}^2) = \frac{M r_+}{\sqrt{M^4 - J^2}}\left(M\,\delta M - \frac{J}{2Mr_+}\delta J\cdot M\right) = \frac{M^2 r_+}{\sqrt{M^4 - J^2}}\bigl(\delta M - \Omega_H \delta J\bigr) \ge 0,$$
provando que $\delta M_{\mathrm{irr}} \ge 0$ e $\delta A_H = 16\pi\,\delta(M_{\mathrm{irr}}^2) \ge 0$!

## Exemplo resolvido

Considere um buraco negro de Kerr com massa $M = 10$ e parâmetro de rotação $a = 6$ (logo $J = aM = 60$, $G = c = 1$).
- Raios do horizonte: $\sqrt{M^2 - a^2} = \sqrt{100 - 36} = 8$, logo $r_+ = 10 + 8 = 18$ e $r_- = 10 - 8 = 2$.
- Limite estático equatorial ($\theta = \pi/2$): $r_{\mathrm{erg}}(\pi/2) = 2M = 20$, o que dá uma espessura equatorial da ergosfera $r_{\mathrm{erg}} - r_+ = 20 - 18 = 2$.
- Velocidade angular do horizonte: $\Omega_H = \frac{a}{2Mr_+} = \frac{6}{2(10)(18)} = \frac{6}{360} = \frac{1}{60}$.
- Massa irredutível ao quadrado: $M_{\mathrm{irr}}^2 = \frac{M r_+}{2} = \frac{10(18)}{2} = 90$, logo $M_{\mathrm{irr}} = \sqrt{90} \approx 9,487$ e a energia rotacional máxima extraível é $M - M_{\mathrm{irr}} \approx 0,513$.

## Contraexemplo

Se a rotação excede o limite extremal ($|a| > M$, **Kerr super-extremal**), o discriminante $M^2 - a^2 < 0$ é negativo e $\Delta(r) = r^2 - 2Mr + a^2$ **não tem raízes reais**! Não há horizonte de eventos algum: a singularidade em anel $\Sigma = 0$ ($r = 0, \theta = \pi/2$) torna-se uma **singularidade nua** visível a observadores distantes, violando a conjectura da censura cósmica fraca de Penrose e, além disso, expondo curvas de tipo tempo fechadas na região próxima a $r < 0$. Note também que o **teorema de Birkhoff falha** para espaços-tempos axisimétricos em rotação: diferentemente de Schwarzschild, a métrica exterior de uma estrela em rotação NÃO é unicamente a de Kerr (os momentos multipolares diferem do valor rígido de Kerr $Q_2 = -M a^2$).

### Erro comum

Os estudantes frequentemente confundem a **fronteira da ergosfera** $r_{\mathrm{erg}}(\theta)$ (onde $g_{tt} = 0$) com o **horizonte de eventos** $r_+$ (onde $\Delta = 0$). Diferentemente de Schwarzschild, onde ambos coincidem em $r = 2M$, no espaço-tempo de Kerr um foguete dentro da ergosfera $r_+ < r < r_{\mathrm{erg}}$ NÃO PODE pairar com $\phi$ fixo, mas AINDA PODE escapar limpidamente de volta ao infinito espacial — apenas cruzar $r_+$ é o ponto sem retorno!

## Conceitos relacionados

Esta aula baseia-se no espaço-tempo de Schwarzschild, no horizonte de eventos e no teorema de Birkhoff. Ela fundamenta a termodinâmica de buracos negros, a astrofísica de discos de acreção e o teorema de unicidade (no-hair) de Kerr.
