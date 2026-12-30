# Superposição de ondas e frequências de batimento

As equações de onda lineares obedecem ao princípio da superposição: qualquer combinação linear de soluções é também uma solução. Quando duas ondas harmônicas de mesma frequência se sobrepõem com uma defasagem fixa, a amplitude resultante depende estritamente dessa diferença de fase. Quando suas frequências diferem ligeiramente, a fase relativa varia de forma constante no tempo, produzindo inchaços periódicos de intensidade sonora chamados batimentos. Músicos afinam cordas levando a taxa de batimento a zero, enquanto receptores ópticos heteródinos medem pequenas variações de frequência de laser a partir de sinais de batimento em fotodiodos.

## Adição fasorial de ondas de mesma frequência

Duas ondas de mesma frequência com amplitudes $A_1, A_2$ e diferença de fase $\Delta\phi$ somam-se como vetores bidimensionais. Pela lei dos cossenos, $A_{\text{res}} = \sqrt{A_1^2 + A_2^2 + 2 A_1 A_2\cos\Delta\phi}$. O alinhamento em fase ($\Delta\phi = 0$) dá $A_1 + A_2$; a oposição de fase ($\Delta\phi = \pi$) dá $|A_1 - A_2|$.

## Frequência de batimento e modulação da portadora

Superpor ondas de amplitudes iguais com frequências próximas $f_1, f_2$ produz uma portadora rápida em $f_{\text{avg}} = (f_1 + f_2)/2$ modulada por uma envoltória lenta $\cos[\pi(f_1 - f_2)t]$. Como a intensidade depende da envoltória ao quadrado, ocorrem dois máximos por período da envoltória, o que estabelece $f_{\text{beat}} = |f_1 - f_2|$.

## Diferenças de fase por comprimento de caminho

Fontes coerentes em fase que emitem comprimento de onda $\lambda$ ao longo de comprimentos de caminho $r_1, r_2$ chegam com diferença de fase $\Delta\phi = (2\pi/\lambda)\Delta r$ ($\Delta r = r_2 - r_1$). Ocorre interferência construtiva em $\Delta r = m\lambda$ ($m \in \mathbb{Z}$), enquanto a interferência destrutiva ocorre em $\Delta r = (m + \frac{1}{2})\lambda$.

## Definição

Para sinais harmônicos $y_j(t) = A_j\cos(2\pi f_j t + \phi_j)$ (unidade $\mathrm{m}$ ou $\mathrm{Pa}$) com frequências $f_j > 0$ ($\mathrm{Hz}$, dimensão $T^{-1}$), a superposição linear dá $y(t) = y_1(t) + y_2(t)$. Para $f_1 = f_2$ com $\Delta\phi = \phi_2 - \phi_1$ ($\mathrm{rad}$):
$$A_{\text{res}} = \sqrt{A_1^2 + A_2^2 + 2 A_1 A_2 \cos\Delta\phi}.$$
Para $A_1 = A_2 = A$ e frequências distintas:
$$f_{\text{avg}} = \frac{f_1 + f_2}{2}, \qquad f_{\text{beat}} = |f_1 - f_2|, \qquad T_{\text{beat}} = \frac{1}{|f_1 - f_2|}.$$

## Dedução

Aplique $\cos\alpha + \cos\beta = 2\cos(\frac{\alpha - \beta}{2})\cos(\frac{\alpha + \beta}{2})$ a $A\cos(2\pi f_1 t) + A\cos(2\pi f_2 t)$:
$$y(t) = 2A\cos[\pi(f_1 - f_2)t]\cos[\pi(f_1 + f_2)t].$$
A envoltória atinge magnitude de pico $2A$ sempre que $\pi|f_1 - f_2|t = n\pi$, espaçados por $T_{\text{beat}} = 1/|f_1 - f_2|$, o que prova $f_{\text{beat}} = |f_1 - f_2|$.

## Exemplo resolvido

Dois diapasões de amplitudes iguais emitem $f_1 = 440\,\mathrm{Hz}$ e $f_2 = 446\,\mathrm{Hz}$. Separadamente, duas ondas coerentes de $500\,\mathrm{Hz}$ com amplitudes $A_1 = 6\,\mathrm{mm}$ e $A_2 = 8\,\mathrm{mm}$ se sobrepõem em $\Delta\phi = \pi/2$. Encontre $f_{\text{beat}}$, $f_{\text{avg}}$ e $A_{\text{res}}$.

1. Batimentos: $f_{\text{beat}} = |446 - 440| = 6\,\mathrm{Hz}$; portadora: $f_{\text{avg}} = (440 + 446)/2 = 443\,\mathrm{Hz}$. Verificação de unidades: ambas em $\mathrm{Hz}$.
2. Soma fasorial em quadratura ($\cos(\pi/2) = 0$): $A_{\text{res}} = \sqrt{6^2 + 8^2 + 0} = \sqrt{100} = 10\,\mathrm{mm}$.

## Casos limites e validade

Quando $f_2 \to f_1$, $f_{\text{beat}} \to 0$ e $T_{\text{beat}} \to \infty$, recuperando a interferência de amplitude constante e estável. Quando $|f_1 - f_2|$ se aproxima de $f_{\text{avg}}$, a envoltória oscila tão rápido quanto a portadora e o ouvido percebe dois tons separados em vez de batimentos rítmicos. Em meios não lineares, a superposição falha e a mistura cria diretamente tons de soma e diferença $f_1 \pm f_2$.

### Erro comum

Um erro clássico de fator dois é escrever $f_{\text{beat}} = |f_1 - f_2|/2$ ao ler $\pi(f_1 - f_2)t$ diretamente. Tanto as cristas positivas quanto as negativas da envoltória cosseno produzem intensidade máxima da onda, dobrando a taxa de batimento audível para $|f_1 - f_2|$.

## Conceitos relacionados

Esta aula se baseia em Ondas viajantes e a equação de onda linear. Ela leva diretamente a Relações de dispersão, velocidade de fase e velocidade de grupo e Coerência e interferência de Young em fenda dupla.
