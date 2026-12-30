# Comutadores e incerteza generalizada

Por que um átomo de hidrogênio pode carregar energia bem definida $E_n$, $L^2$ bem definido e $L_z$ bem definido simultaneamente, sem nunca ter $L_x$ e $L_y$ bem definidos ao mesmo tempo? O objeto que governa isso é o comutador $[\hat{A}, \hat{B}] = \hat{A}\hat{B} - \hat{B}\hat{A}$. Dois observáveis hermitianos compartilham uma base completa de autovetores comuns — permitindo medição simultânea sem perturbação — se e somente se eles comutam ($[\hat{A}, \hat{B}] = 0$). Sempre que $[\hat{A}, \hat{B}] \neq 0$, Howard Robertson provou em 1929 que seus desvios obedecem a $\sigma_A\sigma_B \ge \frac{1}{2}|\langle[\hat{A}, \hat{B}]\rangle|$, unificando a complementaridade entre posição-momento, momento angular e spin.

## Álgebra de comutadores e identidades canônicas

O comutador é bilinear, antissimétrico ($[\hat{B}, \hat{A}] = -[\hat{A}, \hat{B}]$) e obedece às regras de Leibniz $[\hat{A}, \hat{B}\hat{C}] = [\hat{A}, \hat{B}]\hat{C} + \hat{B}[\hat{A}, \hat{C}]$ e $[\hat{A}\hat{B}, \hat{C}] = \hat{A}[\hat{B}, \hat{C}] + [\hat{A}, \hat{C}]\hat{B}$. De $[\hat{x}, \hat{p}] = i\hbar$ seguem $[\hat{x}^n, \hat{p}] = i\hbar n\hat{x}^{n-1}$ e $[f(\hat{x}), \hat{p}] = i\hbar f'(\hat{x})$.

## Observáveis compatíveis e conjuntos completos (CSCO)

Quando $[\hat{A}, \hat{B}] = 0$, medir $\hat{B}$ preserva um autovalor bem definido de $\hat{A}$. Um conjunto maximal de observáveis que comutam mutuamente e cujos autovalores conjuntos especificam de forma única cada vetor da base — como $\{\hat{H}, \hat{L}^2, \hat{L}_z\}$ para o hidrogênio sem spin — forma um conjunto completo de observáveis que comutam (CSCO).

## Desigualdade de incerteza generalizada de Robertson

Para qualquer par hermitiano $\hat{A}, \hat{B}$ em $|\psi\rangle$ normalizado, $\sigma_A\sigma_B \ge \frac{1}{2}|\langle\psi|[\hat{A}, \hat{B}]|\psi\rangle|$. Diferentemente do limite canônico constante $\hbar/2$, o lado direito depende do estado: $\sigma_{L_x}\sigma_{L_y} \ge \frac{\hbar}{2}|\langle L_z\rangle|$ se anula quando $\langle L_z\rangle = 0$.

## Definição

Defina $[\hat{A}, \hat{B}] = \hat{A}\hat{B} - \hat{B}\hat{A}$, $\{\hat{A}, \hat{B}\} = \hat{A}\hat{B} + \hat{B}\hat{A}$ e $\Delta\hat{A} = \hat{A} - \langle\hat{A}\rangle\hat{I}$. Para $\hat{A}, \hat{B}$ hermitianos (unidades de $A$ vezes $B$):
$$\sigma_A^2\sigma_B^2 \ge \left|\frac{1}{2i}\langle[\hat{A}, \hat{B}]\rangle\right|^2 + \left|\frac{1}{2}\langle\{\Delta\hat{A}, \Delta\hat{B}\}\rangle\right|^2 \implies \sigma_A\sigma_B \ge \frac{1}{2}\left|\langle[\hat{A}, \hat{B}]\rangle\right|.$$

## Dedução

Tome $|f\rangle = \Delta\hat{A}|\psi\rangle$ e $|g\rangle = \Delta\hat{B}|\psi\rangle$. Cauchy-Schwarz fornece $\sigma_A^2\sigma_B^2 = \langle f|f\rangle\langle g|g\rangle \ge |\langle f|g\rangle|^2 = (\mathrm{Re}\,\langle f|g\rangle)^2 + (\mathrm{Im}\,\langle f|g\rangle)^2$. Separando $\Delta\hat{A}\Delta\hat{B} = \frac{1}{2}\{\Delta\hat{A}, \Delta\hat{B}\} + \frac{1}{2}[\hat{A}, \hat{B}]$ obtém-se $\mathrm{Im}\,\langle f|g\rangle = \frac{1}{2i}\langle[\hat{A}, \hat{B}]\rangle$; descartando $(\mathrm{Re}\,\langle f|g\rangle)^2 \ge 0$ resta $\sigma_A\sigma_B \ge \frac{1}{2}|\langle[\hat{A}, \hat{B}]\rangle|$.

## Exemplo resolvido

Encontre o limite inferior de Robertson para (a) $\sigma_{x^3}\sigma_p$ quando $\langle x^2\rangle = 9,0\,\mathrm{nm^2}$ e (b) $\sigma_{S_x}\sigma_{S_y}$ quando $\langle S_z\rangle = 0,30\hbar$.

1. $[\hat{x}^3, \hat{p}] = 3i\hbar\hat{x}^2 \implies \sigma_{x^3}\sigma_p \ge 1,5\hbar(9,0\,\mathrm{nm^2}) = 13,5\,\hbar\cdot\mathrm{nm^2}$.
2. $[\hat{S}_x, \hat{S}_y] = i\hbar\hat{S}_z \implies \sigma_{S_x}\sigma_{S_y} \ge \frac{1}{2}\hbar(0,30\hbar) = 0,15\,\hbar^2$.

## Casos limites e validade

Quando $[\hat{A}, \hat{B}] = 0$, o limite se anula, de modo que existem autoestados simultâneos. Para $\hat{x}, \hat{p}$, $[\hat{x}, \hat{p}] = i\hbar$ recupera $\sigma_x\sigma_p \ge \hbar/2$. Mesmo quando $[\hat{A}, \hat{B}] \neq 0$, estados especiais podem dar $\langle[\hat{A}, \hat{B}]\rangle = 0$ (como $\ell = 0$ para $\hat{L}_x, \hat{L}_y$).

### Erro comum

Estudantes frequentemente afirmam que $[\hat{A}, \hat{B}] \neq 0$ força $\sigma_A\sigma_B > 0$ em TODO estado. Como o limite usa $\langle[\hat{A}, \hat{B}]\rangle$, um orbital $s$ ($\ell = 0$) tem $\sigma_{L_x} = \sigma_{L_y} = 0$.

## Conceitos relacionados

Esta aula se baseia em Operadores hermitianos e medição espectral e na Relação de incerteza de Heisenberg entre posição e momento. Ela leva diretamente a Evolução temporal unitária e representação de Heisenberg e Álgebra do momento angular orbital.
