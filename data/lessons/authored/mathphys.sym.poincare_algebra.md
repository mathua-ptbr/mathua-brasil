# Grupo de Poincaré, invariantes de Casimir e álgebra de Lie

A simetria relativística completa combina as transformações de Lorentz com as translações do espaço-tempo no **grupo de Poincaré** de dez dimensões $\mathrm{ISO}^{+}(1, 3) = \mathbb{R}^{1,3} \rtimes \mathrm{SO}^{+}(1, 3)$ (e sua cobertura dupla universal $\widetilde{\mathcal{P}} = \mathbb{R}^{1,3} \rtimes \mathrm{SL}(2, \mathbb{C})$). Todo sistema quântico relativístico elementar se transforma segundo uma representação unitária irredutível de $\widetilde{\mathcal{P}}$. Pelo lema de Schur, os dois operadores de Casimir polinomiais da álgebra de Lie de Poincaré — o quadrado do quadrimomento $P^2$ e o quadrado do pseudovetor de Pauli-Lubanski $W^2$ — atuam como constantes em toda representação irredutível, dando a origem exata, em termos de teoria de grupos, da **massa** e do **spin**.

## Produto semidireto e os dez geradores de Poincaré

Um elemento $(a, \Lambda) \in \mathbb{R}^{1,3} \rtimes \mathrm{SO}^{+}(1, 3)$ atua no espaço-tempo de Minkowski por $x \mapsto \Lambda x + a$, com multiplicação de grupo $(a_1, \Lambda_1)(a_2, \Lambda_2) = (a_1 + \Lambda_1 a_2,\, \Lambda_1\Lambda_2)$. Sua álgebra de Lie de dez dimensões $\mathfrak{iso}(1, 3)$ é gerada por quatro geradores de translação $P_\mu$ ($\mu = 0, 1, 2, 3$) e seis geradores de Lorentz antissimétricos $M_{\mu\nu} = -M_{\nu\mu}$ (codificando as rotações $J_i = \frac{1}{2}\varepsilon_{ijk}M_{jk}$ e os boosts $K_i = M_{0i}$). As relações de estrutura (assinatura $(+, -, -, -)$, $\hbar = c = 1$) são:
$$[P_\mu, P_\nu] = 0, \qquad [M_{\mu\nu}, P_\rho] = i(\eta_{\nu\rho}P_\mu - \eta_{\mu\rho}P_\nu),$$
$$[M_{\mu\nu}, M_{\rho\sigma}] = i(\eta_{\nu\rho}M_{\mu\sigma} - \eta_{\mu\rho}M_{\nu\sigma} - \eta_{\nu\sigma}M_{\mu\rho} + \eta_{\mu\sigma}M_{\nu\rho}).$$

## Pseudovetor de Pauli-Lubanski e os dois operadores de Casimir

Como as translações não comutam com as transformações de Lorentz, nem $J^2$ nem $M_{\mu\nu}M^{\mu\nu}$ comutam com $P_\rho$. Em vez disso, define-se o **quadrivetor de Pauli-Lubanski**
$$W^\mu = -\frac{1}{2}\varepsilon^{\mu\nu\rho\sigma} M_{\nu\rho} P_\sigma \qquad (\varepsilon^{0123} = +1).$$
Ele satisfaz $W_\mu P^\mu = 0$, $[W_\mu, P_\nu] = 0$ e $[W_\mu, W_\nu] = -i\varepsilon_{\mu\nu\rho\sigma} W^\rho P^\sigma$. Portanto, os dois escalares de Lorentz
$$C_1 = P_\mu P^\mu = (P^0)^2 - \mathbf{P}^2, \qquad C_2 = W_\mu W^\mu$$
comutam com todos os dez geradores $P_\mu$ e $M_{\mu\nu}$: são os dois **invariantes de Casimir** independentes da álgebra de Poincaré.

## Massa e spin a partir dos autovalores de Casimir

Em uma representação unitária irredutível com momento tipo tempo $P^2 = m^2 > 0$, vá para o referencial de repouso, onde $p^\mu = (m, 0, 0, 0)$. Aí $W^0 = 0$ e $W^i = m J^i$ (a menos de uma convenção global de sinal), de modo que $W_\mu W^\mu = -\mathbf{W}^2 = -m^2 \mathbf{J}^2 = -m^2 s(s+1)$. Assim, a massa $m = \sqrt{C_1}$ e o spin $s$ (a partir de $-C_2/m^2 = s(s+1)$) são literalmente os dois autovalores dos invariantes de Casimir de Poincaré!

## Definição

O **grupo de Poincaré restrito** é o produto semidireto $\mathcal{P}_+^\uparrow = \mathbb{R}^{1,3} \rtimes \mathrm{SO}^{+}(1, 3)$ com produto $(a_1, \Lambda_1)(a_2, \Lambda_2) = (a_1 + \Lambda_1 a_2, \Lambda_1 \Lambda_2)$ e álgebra de Lie $\mathfrak{iso}(1, 3)$ gerada por $\{P_\mu, M_{\mu\nu}\}$. O **vetor de Pauli-Lubanski** é $W^\mu = -\frac{1}{2}\varepsilon^{\mu\nu\rho\sigma} M_{\nu\rho} P_\sigma$; os **invariantes de Casimir de Poincaré** são $C_1 = P_\mu P^\mu$ e $C_2 = W_\mu W^\mu$ na álgebra envolvente universal $\mathcal{U}(\mathfrak{iso}(1, 3))$.

## Teorema

**Invariância dos Casimires de Poincaré.** Tanto $C_1 = P_\mu P^\mu$ quanto $C_2 = W_\mu W^\mu$ pertencem ao centro de $\mathcal{U}(\mathfrak{iso}(1, 3))$, isto é, $[C_k, P_\alpha] = 0$ e $[C_k, M_{\alpha\beta}] = 0$ para $k = 1, 2$ e todos $\alpha, \beta$. Em qualquer representação unitária irredutível massiva com $P^2 = m^2 > 0$ e spin $s \in \frac{1}{2}\mathbb{Z}_{\ge 0}$,
$$C_1 = m^2 I, \qquad C_2 = -m^2 s(s + 1) I.$$

## Demonstração

Primeiro verifique $C_1 = P_\mu P^\mu$: claramente $[P_\mu P^\mu, P_\alpha] = 0$ porque $[P_\mu, P_\alpha] = 0$. Para $M_{\alpha\beta}$, use a regra de derivação $[M_{\alpha\beta}, P_\mu P^\mu] = [M_{\alpha\beta}, P_\mu]P^\mu + P_\mu[M_{\alpha\beta}, P^\mu]$:
$$[M_{\alpha\beta}, P_\mu]P^\mu = i(\eta_{\beta\mu}P_\alpha - \eta_{\alpha\mu}P_\beta)P^\mu = i(P_\alpha P_\beta - P_\beta P_\alpha) = 0$$
já que $P_\alpha$ e $P_\beta$ comutam. Assim, $C_1$ é central.

A seguir, verifique $W^\mu = -\frac{1}{2}\varepsilon^{\mu\nu\rho\sigma}M_{\nu\rho}P_\sigma$. Calcular $[W^\mu, P_\alpha]$ dá
$$[W^\mu, P_\alpha] = -\frac{1}{2}\varepsilon^{\mu\nu\rho\sigma}[M_{\nu\rho}, P_\alpha]P_\sigma = -\frac{i}{2}\varepsilon^{\mu\nu\rho\sigma}(\eta_{\rho\alpha}P_\nu - \eta_{\nu\alpha}P_\rho)P_\sigma = -i\varepsilon^{\mu\nu\rho\sigma}\eta_{\rho\alpha}P_\nu P_\sigma = 0$$
porque $\varepsilon^{\mu\nu\rho\sigma}$ é antissimétrico em $(\nu, \sigma)$ enquanto $P_\nu P_\sigma$ é simétrico! Portanto, $[W_\mu W^\mu, P_\alpha] = 0$. Além disso, como $W^\mu$ é construído a partir dos tensores $M_{\nu\rho}, P_\sigma$ e do tensor de Levi-Civita $\varepsilon^{\mu\nu\rho\sigma}$, que é invariante por $\mathrm{SO}^{+}(1, 3)$, ele se transforma como um quadrivetor de Lorentz: $[M_{\alpha\beta}, W_\mu] = i(\eta_{\beta\mu}W_\alpha - \eta_{\alpha\mu}W_\beta)$. Logo,
$$[M_{\alpha\beta}, W_\mu W^\mu] = [M_{\alpha\beta}, W_\mu]W^\mu + W_\mu[M_{\alpha\beta}, W^\mu] = i(W_\alpha W_\beta - W_\beta W_\alpha) + i(W_\beta W_\alpha - W_\alpha W_\beta) = 0$$
por cancelamento exato, ainda que $W_\alpha$ e $W_\beta$ não comutem! Por fim, no referencial de repouso $p = (m, 0, 0, 0)$ obtemos $W^0 = 0$ e $W^i = -\frac{1}{2}\varepsilon^{ijk0}M_{jk}m = m J^i$, de modo que $C_2 = (W^0)^2 - \mathbf{W}^2 = -m^2 \mathbf{J}^2 = -m^2 s(s+1)$.

## Exemplo resolvido

Uma partícula relativística massiva tem massa de repouso $m = 4$ (em unidades naturais $\hbar = c = 1$) e spin $s = 3/2$. Calcule os dois autovalores de Casimir de Poincaré:
$$C_1 = m^2 = 4^2 = 16,$$
$$C_2 = -m^2 s(s + 1) = -16 \cdot \frac{3}{2}\cdot\frac{5}{2} = -16 \cdot \frac{15}{4} = -60.$$
Verifique a identidade de ortogonalidade $W_\mu P^\mu = 0$ em um referencial impulsionado onde $p^\mu = (5, 0, 0, 3)$ (confirmando $p^2 = 25 - 9 = 16 = m^2$): para helicidade $\lambda = +3/2$, o quadrivetor de spin longitudinal é $W^\mu = \lambda(3, 0, 0, 5) = (9/2, 0, 0, 15/2)$, satisfazendo $W\cdot p = (9/2)(5) - (15/2)(3) = 45/2 - 45/2 = 0$.

## Contraexemplo

Para uma partícula **sem massa** ($m = 0$, $p^\mu = (\omega, 0, 0, \omega)$ com $\omega > 0$), ambos os invariantes de Casimir se anulam identicamente: $C_1 = p^2 = 0$ e (para representações de helicidade discreta de spin finito, em que $W^\mu = \lambda P^\mu$) $C_2 = W^2 = \lambda^2 P^2 = 0$. Assim, $C_1$ e $C_2$ sozinhos **não** distinguem um fóton (helicidade $\pm 1$) de um gráviton (helicidade $\pm 2$) ou de um neutrino de Weyl (helicidade $-1/2$)! Em vez disso, na órbita nula $P^2 = 0$, a constante de proporcionalidade $\lambda$ em $W^\mu = \lambda P^\mu$ (helicidade) é o número quântico invariante de Lorentz que classifica as partículas sem massa.

### Erro comum

Os estudantes frequentemente tentam tratar $\mathbf{J}^2 = J_1^2 + J_2^2 + J_3^2$ como um operador de spin invariante de Lorentz ou de Poincaré. Sob boosts de Lorentz, os momentos angulares orbital e de spin se misturam porque $[K_i, J_j] = i\varepsilon_{ijk}K_k \neq 0$ e $[M_{0i}, P_j] \neq 0$; apenas o escalar covariante de Pauli-Lubanski $W_\mu W^\mu$ comuta com todos os boosts e translações.

## Conceitos relacionados

Esta aula se baseia na estrutura do grupo de Lorentz e na cobertura SL(2,C) e em álgebras de Lie e colchete de Lie. Ela fornece a base para Representações induzidas e a classificação de partículas de Wigner.
