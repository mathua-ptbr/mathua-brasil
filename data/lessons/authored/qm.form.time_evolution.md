# Evolução temporal unitária e quadro de Heisenberg

No quadro de Schrödinger, os vetores de estado $|\psi(t)\rangle$ giram pelo espaço de Hilbert enquanto os operadores permanecem fixos. Preservar todos os produtos internos $\langle\phi(t)|\psi(t)\rangle = \langle\phi(0)|\psi(0)\rangle$ exige que a evolução temporal seja dada por um operador unitário $\hat{U}(t) = e^{-i\hat{H}t/\hbar}$ ($\hat{U}^\dagger\hat{U} = \hat{I}$). Werner Heisenberg mostrou que podemos, de forma equivalente, manter os estados fixos em $|\psi(0)\rangle$ e girar os operadores por meio de $\hat{A}_H(t) = \hat{U}^\dagger(t)\hat{A}_S\hat{U}(t)$, obtendo previsões experimentais idênticas, além de equações de movimento para os operadores que espelham diretamente a mecânica clássica e a teoria quântica de campos.

## Operador de evolução temporal unitária

Para $\hat{H}$ independente do tempo, $\hat{U}(t) = \exp(-i\hat{H}t/\hbar) = \sum_n e^{-i E_n t/\hbar}|E_n\rangle\langle E_n|$ leva $|\psi(0)\rangle$ em $|\psi(t)\rangle$. A unitariedade $\hat{U}^\dagger\hat{U} = \hat{I}$ garante a conservação da norma e a reversão temporal exata $\hat{U}(-t) = \hat{U}^\dagger(t)$.

## Quadro de Heisenberg e equações de movimento para operadores

Definir $\hat{A}_H(t) = \hat{U}^\dagger(t)\hat{A}_S\hat{U}(t)$ deixa todos os valores esperados inalterados e fornece $\frac{\mathrm{d}\hat{A}_H}{\mathrm{d}t} = \frac{i}{\hbar}[\hat{H}, \hat{A}_H] + (\frac{\partial\hat{A}}{\partial t})_H$. Todo operador estático que comuta com $\hat{H}$ é uma constante de movimento exata.

## Soluções exatas para operadores via Baker-Campbell-Hausdorff

Hamiltoianos simples fornecem soluções fechadas no quadro de Heisenberg: partícula livre $\hat{x}_H(t) = \hat{x}_0 + (\hat{p}_0/m)t$; oscilador harmônico $\hat{a}_H(t) = \hat{a}_0 e^{-i\omega t}$; spin em precessão sob $\hat{H} = \omega_0\hat{S}_z$ obedece a $\hat{S}_{x,H}(t) = \hat{S}_x\cos(\omega_0 t) - \hat{S}_y\sin(\omega_0 t)$.

## Definição

Para $\hat{H}$ hermitiano estático (em $\mathrm{J}$ ou $\mathrm{eV}$) e tempo $t \in \mathbb{R}$ (em $\mathrm{s}$), $\hat{U}(t) = e^{-i\hat{H}t/\hbar}$ obedece a $\hat{U}^\dagger\hat{U} = \hat{I}$ e
$$|\psi_S(t)\rangle = \hat{U}(t)|\psi_H\rangle, \qquad \hat{A}_H(t) = \hat{U}^\dagger(t)\hat{A}_S\hat{U}(t), \qquad \frac{\mathrm{d}\hat{A}_H}{\mathrm{d}t} = \frac{i}{\hbar}[\hat{H}, \hat{A}_H] + \left(\frac{\partial\hat{A}}{\partial t}\right)_H.$$

## Dedução

Derivar $\hat{U}(t) = e^{-i\hat{H}t/\hbar}$ fornece $i\hbar\dot{\hat{U}} = \hat{H}\hat{U}$ e $-i\hbar\dot{\hat{U}}^\dagger = \hat{U}^\dagger\hat{H}$. Aplicar a regra do produto a $\hat{A}_H(t) = \hat{U}^\dagger\hat{A}_S\hat{U}$ com $[\hat{H}, \hat{U}] = 0$ fornece imediatamente $\frac{\mathrm{d}\hat{A}_H}{\mathrm{d}t} = \frac{i}{\hbar}[\hat{H}, \hat{A}_H] + (\partial_t\hat{A})_H$.

## Exemplo resolvido

Um spin-1/2 sob $\hat{H} = \omega_0\hat{S}_z$ ($\omega_0 = 4,0 \times 10^8\,\mathrm{rad/s}$) parte do estado $|+x\rangle$. Determine $T_L$, $\langle S_x(t)\rangle/(\hbar/2)$ em $\omega_0 t = \pi/3$ e a probabilidade de sobrevivência $|\langle +x|\psi(t)\rangle|^2$.

1. Período de Larmor: $T_L = 2\pi/\omega_0 \approx 15,7\,\mathrm{ns}$ (unidade $\mathrm{s}$).
2. Precessão: $\langle S_x(t)\rangle/(\hbar/2) = \cos(\pi/3) = 0,50$; sobrevivência: $\cos^2(\omega_0 t/2) = \cos^2(\pi/6) = 0,75$.

## Casos limites e validade

Quando $t \to 0$, $\hat{U}(t) = \hat{I} - \frac{it}{\hbar}\hat{H} + \mathcal{O}(t^2)$ identifica $\hat{H}/\hbar$ como o gerador infinitesimal de translação temporal. Quando $[\hat{H}(t_1), \hat{H}(t_2)] \neq 0$, uma exponencial de Dyson com ordenação temporal substitui $e^{-i\int\hat{H}\,\mathrm{d}t/\hbar}$; sistemas abertos dissipativos exigem a evolução não unitária de Lindblad.

### Erro comum

Um erro de sinal frequente é escrever $\frac{\mathrm{d}\hat{A}_H}{\mathrm{d}t} = -\frac{i}{\hbar}[\hat{H}, \hat{A}_H]$ em vez de $+\frac{i}{\hbar}[\hat{H}, \hat{A}_H] = \frac{1}{i\hbar}[\hat{A}_H, \hat{H}]$. Lembre-se de que $1/i = -i$ e que trocar a ordem dos argumentos do comutador inverte o sinal.

## Conceitos relacionados

Esta aula se apoia em Comutadores e incerteza generalizada e na Equação de Schrödinger dependente do tempo. Ela leva diretamente a Perturbações dependentes do tempo e regra de ouro de Fermi e ao Teorema de Stone e grupos unitários fortemente contínuos.
