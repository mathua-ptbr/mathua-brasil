# Reflexão, refração e equações de Fresnel

Quando uma onda eletromagnética incide sobre uma fronteira lisa entre dois meios transparentes de índices de refração $n_1$ e $n_2$, parte de sua energia reflete de volta para o meio 1 e parte é transmitida para o meio 2. Igualar os campos elétrico e magnético tangenciais através da fronteira em cada ponto e em cada instante fixa tanto as direções das ondas (lei da reflexão e lei de Snell) quanto as amplitudes exatas refletida e transmitida — as **equações de Fresnel**. Como as condições de contorno tratam os campos elétricos paralelos ao plano de incidência (polarização $p$) de forma diferente dos campos perpendiculares a ele (polarização $s$), a reflexão oblíqua naturalmente polariza a luz e se anula completamente para ondas com polarização $p$ no ângulo de Brewster.

## Lei de Snell e ângulo crítico para reflexão interna total

Igualar a fase da onda ao longo da interface força as ondas incidente, refletida e transmitida a compartilhar a mesma componente tangencial do vetor de onda:
$$\theta_r = \theta_i, \qquad n_1 \sin\theta_i = n_2 \sin\theta_t.$$
Quando a luz viaja de um meio mais denso para um meio menos denso ($n_1 > n_2$), $\theta_t$ atinge $90^\circ$ no **ângulo crítico**
$$\sin\theta_c = \frac{n_2}{n_1}.$$
Para todos os ângulos de incidência $\theta_i > \theta_c$, nenhuma onda propagante entra no meio 2 e ocorre a **reflexão interna total** ($R = 1$) — o mecanismo de guiamento das fibras ópticas.

## Refletância e transmitância de Fresnel na incidência normal

Na incidência normal ($\theta_i = 0^\circ$) entre dielétricos não magnéticos ($\mu_{r1} = \mu_{r2} = 1$), as polarizações $s$ e $p$ tornam-se indistinguíveis. O coeficiente de reflexão em amplitude $r$, a refletância em potência $R = |r|^2$ e a transmitância em potência $T$ são
$$r = \frac{n_1 - n_2}{n_1 + n_2}, \qquad R = \left(\frac{n_1 - n_2}{n_1 + n_2}\right)^2, \qquad T = 1 - R = \frac{4 n_1 n_2}{(n_1 + n_2)^2}.$$
Quando $n_2 > n_1$ (reflexão externa, como do ar para o vidro), $r < 0$, indicando uma inversão de fase de $\pi$ ($180^\circ$) do campo elétrico refletido.

## Ângulo polarizante de Brewster para reflexão nula da onda p

Para incidência oblíqua entre dielétricos não magnéticos, a reflexão com polarização $p$ se anula quando os raios refletido e transmitido tornam-se perpendiculares ($\theta_B + \theta_t = 90^\circ$), o que fornece o **ângulo de Brewster**
$$\tan\theta_B = \frac{n_2}{n_1}.$$
Em $\theta_i = \theta_B$, a luz refletida é $100\%$ polarizada em $s$ (paralela à superfície), o que explica por que óculos de sol com polarização vertical bloqueiam o brilho horizontal refletido em estradas e na água.

## Definição

Os ângulos $\theta_i, \theta_r, \theta_t$ são sempre medidos a partir da **normal** $\hat{\mathbf{n}}$ à interface (em radianos ou graus). Os índices de refração $n_1, n_2 \ge 1$ são adimensionais. O **plano de incidência** contém $\mathbf{k}_i$ e $\hat{\mathbf{n}}$. A refletância $R = I_r / I_i$ e a transmitância $T = (I_t\cos\theta_t)/(I_i\cos\theta_i)$ são frações de potência adimensionais que satisfazem a conservação de energia $R + T = 1$ em meios sem perdas.

## Dedução

Considere uma onda plana de incidência normal viajando ao longo de $+\hat{\mathbf{z}}$ do meio 1 ($n_1$) para o meio 2 ($n_2$) através de $z = 0$, com campo incidente $\mathbf{E}_i = E_0\hat{\mathbf{x}}$, refletido $\mathbf{E}_r = E_r\hat{\mathbf{x}}$ (propagando ao longo de $-\hat{\mathbf{z}}$) e transmitido $\mathbf{E}_t = E_t\hat{\mathbf{x}}$. Usando $\mathbf{B} = (n/c)\hat{\mathbf{k}}\times\mathbf{E}$, os campos magnéticos são $B_i = (n_1/c)E_0\hat{\mathbf{y}}$, $B_r = -(n_1/c)E_r\hat{\mathbf{y}}$ e $B_t = (n_2/c)E_t\hat{\mathbf{y}}$. A continuidade de $\mathbf{E}$ tangencial e de $\mathbf{H} = \mathbf{B}/\mu_0$ em $z = 0$ fornece duas equações algébricas:
$$E_0 + E_r = E_t, \qquad n_1(E_0 - E_r) = n_2 E_t.$$
Eliminando $E_t$, obtém-se $n_1(E_0 - E_r) = n_2(E_0 + E_r) \implies r = E_r/E_0 = (n_1 - n_2)/(n_1 + n_2)$ e $t = E_t/E_0 = 2n_1/(n_1 + n_2)$. Calculando as razões de fluxo de Poynting na incidência normal, obtém-se $R = r^2 = \left(\frac{n_1 - n_2}{n_1 + n_2}\right)^2$ e $T = \frac{n_2}{n_1} t^2 = \frac{4 n_1 n_2}{(n_1 + n_2)^2}$, verificando identicamente que $R + T = 1$.

## Exemplo resolvido

Um feixe de laser no ar ($n_1 = 1,00$) incide sobre uma janela plana de vidro crown ($n_2 = 1,50$). Calcule a refletância $R$ e a transmitância $T$ na incidência normal, o ângulo de Brewster $\theta_B$ e o ângulo crítico $\theta_c$ para a luz tentando sair do vidro de volta para o ar.

1. Refletância normal:
$$R = \left(\frac{1,00 - 1,50}{1,00 + 1,50}\right)^2 = \left(\frac{-0,50}{2,50}\right)^2 = (-0,20)^2 = 0,040 \quad (4,0\%).$$
2. Transmitância normal: $T = 1 - R = 0,960$ ($96,0\%$).
3. Ângulo de Brewster: $\theta_B = \arctan(1,50/1,00) = \arctan(1,50) \approx 56,31^\circ$.
4. Ângulo crítico (vidro para ar): $\theta_c = \arcsin(1,00/1,50) = \arcsin(0,6667) \approx 41,81^\circ$.
Verificação de unidades: $R$ e $T$ são frações adimensionais em $[0, 1]$ que somam 1,000; $\theta_B$ e $\theta_c$ são ângulos em graus.

## Casos limites e validade

- **Limite de índices iguais ($n_2 \to n_1$):** $r \to 0$, $R \to 0$ e $T \to 1$; a fronteira desaparece opticamente.
- **Limite de incidência rasante ($\theta_i \to 90^\circ$):** Tanto $R_s \to 1$ quanto $R_p \to 1$, independentemente de $n_1, n_2$, o que explica por que até vidro fosco ou água se comporta como espelho em ângulos rasantes muito pequenos.
- **Requisito de interface lisa:** As equações de Fresnel supõem que a rugosidade da superfície é muito menor que $\lambda$ e que os meios são lineares e não absorventes (meios absorventes introduzem $n$ complexo $n = n' + i\kappa$).

### Erro comum

Calcular a transmitância em potência $T$ como $|t|^2$ em vez de $(n_2/n_1)|t|^2$ na incidência normal (esquecendo que a intensidade de Poynting escala como $n E^2$, o que quebra $R + T = 1$). Outro erro é inverter $n_1$ e $n_2$ em $\sin\theta_c = n_2/n_1$ e obter $\sin\theta_c > 1$.

## Conceitos relacionados

Esta aula se baseia em Ondas eletromagnéticas planas e polarização, Condições de contorno eletrostáticas entre dielétricos e Condições de contorno magnetostáticas entre meios. Ela fornece a base para o princípio de Fermat, espelhos e lentes delgadas e Interferência em filmes finos e deslocamentos de fase.
