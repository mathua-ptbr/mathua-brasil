# Simetrias de paridade, conjugação de carga e reversão temporal

Além das transformações contínuas de Poincaré, a física relativística admite três simetrias discretas fundamentais: a inversão espacial **paridade** $\mathcal{P}$ ($\mathbf{x} \mapsto -\mathbf{x}$), a troca partícula-antipartícula **conjugação de carga** $\mathcal{C}$ e a reversão do movimento **reversão temporal** $\mathcal{T}$ ($t \mapsto -t$). Embora a interação fraca viole notoriamente $\mathcal{P}$, $\mathcal{C}$ e até mesmo o produto $\mathcal{CP}$, o **teorema CPT** prova que toda teoria quântica de campos local, Lorentz-invariante e hermitiana é estritamente invariante sob a simetria antiunitária combinada $\Theta = \mathcal{C}\mathcal{P}\mathcal{T}$, forçando a igualdade exata de massas e tempos de vida entre partículas e antipartículas.

## Operadores discretos sobre espinores de Dirac e bilineares

Na representação de Dirac (com métrica $\eta = \operatorname{diag}(+1, -1, -1, -1)$), a paridade atua unitariamente sobre o campo de Dirac como $\mathcal{P}\psi(t, \mathbf{x})\mathcal{P}^{-1} = \eta_P \gamma^0 \psi(t, -\mathbf{x})$ ($|\eta_P| = 1$). Como $\gamma^0 \gamma_5 \gamma^0 = -\gamma_5$, a paridade troca os espinores de Weyl canhotos e destros ($\psi_L \leftrightarrow \psi_R$) e multiplica os bilineares de Dirac por paridades intrínsecas definidas: escalar $\bar{\psi}\psi$ ($+1$), pseudoescalar $i\bar{\psi}\gamma_5\psi$ ($-1$), vetor $\bar{\psi}\gamma^\mu\psi$ ($+1$ para $\mu=0$, $-1$ para $\mu=i$ espacial) e vetor axial $\bar{\psi}\gamma^\mu\gamma_5\psi$ ($-1$ para $\mu=0$, $+1$ para $\mu=i$). Notavelmente, um antiférmion carrega a paridade intrínseca **oposta** à do seu férmion ($\eta_{\bar{f}} = -\eta_f$), de modo que um par férmion-antiférmion com momento angular orbital $L$ tem paridade total $P = (-1)^{L+1}$!

## Conjugação de carga e reversão temporal antiunitária

A conjugação de carga $\mathcal{C}$ é um operador unitário no espaço de Fock que troca partículas e antipartículas enquanto inverte a carga elétrica $Q \mapsto -Q$; sobre o espinor de Dirac clássico ela atua como $\psi^c = C\bar{\psi}^T$, onde $C\gamma^\mu C^{-1} = -(\gamma^\mu)^T$ (na base de Dirac, $C = i\gamma^2\gamma^0$). Um **férmion de Majorana** satisfaz a condição autoconjugada $\psi^c = \psi$. Em contraste, o teorema de Wigner força a reversão temporal $\mathcal{T}$ a ser **antiunitária**: $\mathcal{T} i \mathcal{T}^{-1} = -i$, invertendo o momento $\mathbf{p} \mapsto -\mathbf{p}$ e o spin $\mathbf{J} \mapsto -\mathbf{J}$ enquanto preserva a posição $\mathbf{x}$ e a energia $H$.

## Degenerescência de Kramers e o teorema CPT

Para qualquer sistema de spin $s$, aplicar a reversão temporal duas vezes resulta em $\mathcal{T}^2 = (-1)^{2s} I$: $\mathcal{T}^2 = +I$ para spin inteiro (bósons) e $\mathcal{T}^2 = -I$ para spin semi-inteiro (férmions). Sempre que $\mathcal{T}^2 = -I$ e $[H, \mathcal{T}] = 0$, o **teorema de Kramers** garante que todo nível de energia é pelo menos duplamente degenerado! Combinando as três simetrias obtém-se o operador antiunitário $\Theta = \mathcal{C}\mathcal{P}\mathcal{T}$, que inverte todas as quatro coordenadas do espaço-tempo $x^\mu \mapsto -x^\mu$ — uma transformação alcançável suavemente por transformações de Lorentz complexificadas em $\mathrm{SO}(4, \mathbb{C})$ — garantindo simetria $\mathcal{CPT}$ exata para toda QFT local Lorentz-invariante.

## Definição

Em um espaço de Hilbert quântico $\mathcal{H}$ com hamiltoniano $H$, carga $Q$, posição $\mathbf{X}$, momento $\mathbf{P}$ e momento angular $\mathbf{J}$:
1. **Paridade** $\mathcal{P}$ é unitária com $\mathcal{P}(\mathbf{X}, \mathbf{P}, \mathbf{J})\mathcal{P}^{-1} = (-\mathbf{X}, -\mathbf{P}, +\mathbf{J})$.
2. **Conjugação de carga** $\mathcal{C}$ é unitária com $\mathcal{C}Q\mathcal{C}^{-1} = -Q$ e deixa $(\mathbf{X}, \mathbf{P}, \mathbf{J})$ invariantes.
3. **Reversão temporal** $\mathcal{T}$ é antiunitária com $\mathcal{T}(\mathbf{X}, \mathbf{P}, \mathbf{J}, H)\mathcal{T}^{-1} = (+\mathbf{X}, -\mathbf{P}, -\mathbf{J}, +H)$ e $\mathcal{T}^2 = (-1)^{2s} I$ sobre estados de spin $s$.

## Teorema

**Teorema da Degenerescência de Kramers.** Seja $\mathcal{T}$ um operador antiunitário de reversão temporal sobre $\mathcal{H}$ satisfazendo $\mathcal{T}^2 = -I$, e seja $H$ um hamiltoniano autoadjunto que comuta com $\mathcal{T}$ ($H\mathcal{T} = \mathcal{T}H$). Então, para todo autoestado $\psi$ de $H$ com autovalor $E$, o estado $\mathcal{T}\psi$ é um autoestado com a mesma energia $E$ que é estritamente ortogonal a $\psi$: $\langle \psi, \mathcal{T}\psi \rangle = 0$. Consequentemente, todo autovalor de $H$ tem multiplicidade **par**.

## Demonstração

Seja $H\psi = E\psi$ com $\|\psi\| = 1$. Como $E \in \mathbb{R}$ e $H\mathcal{T} = \mathcal{T}H$, aplicando $\mathcal{T}$ obtém-se
$$H(\mathcal{T}\psi) = \mathcal{T}(H\psi) = \mathcal{T}(E\psi) = \bar{E}(\mathcal{T}\psi) = E(\mathcal{T}\psi),$$
logo $\mathcal{T}\psi$ está no mesmo autoespaço $\mathcal{H}_E$ e tem norma $\|\mathcal{T}\psi\| = \|\psi\| = 1$. Para provar a ortogonalidade, use a identidade antiunitária $\langle \mathcal{T}\phi, \mathcal{T}\chi \rangle = \langle \chi, \phi \rangle$ com $\phi = \psi$ e $\chi = \mathcal{T}\psi$:
$$\langle \psi, \mathcal{T}\psi \rangle = \langle \mathcal{T}(\mathcal{T}\psi), \mathcal{T}\psi \rangle = \langle \mathcal{T}^2\psi, \mathcal{T}\psi \rangle = \langle -\psi, \mathcal{T}\psi \rangle = -\langle \psi, \mathcal{T}\psi \rangle.$$
Portanto $2\langle \psi, \mathcal{T}\psi \rangle = 0$, o que dá $\langle \psi, \mathcal{T}\psi \rangle = 0$. Como $\psi$ e $\mathcal{T}\psi$ são vetores ortonormais em $\mathcal{H}_E$, repetindo o argumento sobre o complemento ortogonal $\mathcal{T}$-invariante $\{\psi, \mathcal{T}\psi\}^{\perp} \cap \mathcal{H}_E$ decompõe todo autoespaço de dimensão finita em pares de Kramers ortogonais, provando que $\dim \mathcal{H}_E$ é par.

## Exemplo resolvido

Considere o positrônio (um estado ligado $e^- e^+$ de dois férmions de spin $1/2$) no estado de momento angular orbital $L$ e spin total $S \in \{0, 1\}$. Calcule sua paridade $P$ e seu autovalor de conjugação de carga $C$:
- A paridade inclui a paridade intrínseca oposta $(-1)$ do antiférmion multiplicada pela paridade do harmônico esférico espacial $(-1)^L$: $P = (-1)^{L+1}$.
- A conjugação de carga troca os rótulos $e^-$ e $e^+$, o que, pela antissimetria de Fermi-Dirac, é igual a $(-1)$ vezes a troca de spin $(-1)^{S+1}$ vezes a troca espacial $(-1)^L$: $C = (-1)^{L+S}$.

Para o parapositrônio ($^1 S_0$: $L = 0, S = 0$), $P = (-1)^1 = -1$ e $C = (-1)^0 = +1$, permitindo o decaimento em 2 fótons (já que $C(\gamma) = -1$ dá $C(n\gamma) = (-1)^n = +1$ para $n = 2$). Para o ortopositrônio ($^3 S_1$: $L = 0, S = 1$), $P = -1$ e $C = -1$, proibindo o decaimento em $2\gamma$ e forçando o decaimento em pelo menos 3 fótons!

## Contraexemplo

Ambas as hipóteses do teorema de Kramers — **spin semi-inteiro** ($\mathcal{T}^2 = -I$) e **invariância sob reversão temporal** ($[H, \mathcal{T}] = 0$) — são estritamente necessárias. Primeiro, para um sistema de spin inteiro, como uma partícula de spin 1 ($\mathcal{T}^2 = +I$), a demonstração fornece $\langle \psi, \mathcal{T}\psi \rangle = +\langle \psi, \mathcal{T}\psi \rangle$, sem gerar contradição; de fato, $H = D J_z^2$ ($D > 0$) comuta com $\mathcal{T}$, mas tem um estado fundamental **não degenerado** $|j=1, m=0\rangle$ de energia 0. Segundo, adicionar um campo magnético externo $H_Z = -\mu B_z \sigma_z$ a uma partícula de spin $1/2$ quebra a simetria de reversão temporal ($\mathcal{T}H_Z\mathcal{T}^{-1} = -H_Z \neq H_Z$) e imediatamente separa o dubleto de Kramers em dois níveis não degenerados $\pm\mu B_z$ (desdobramento Zeeman).

### Erro comum

Os estudantes frequentemente tratam a invariância $\mathcal{C}\mathcal{P}\mathcal{T}$ como implicando que $\mathcal{P}$, $\mathcal{C}$ e $\mathcal{T}$ devem ser conservados individualmente, ou pensam que campos elétricos removem a degenerescência de Kramers. Na verdade, um campo cristalino eletrostático arbitrário $V(\mathbf{x})$ comuta com $\mathcal{T}$ e NUNCA pode separar um dubleto de Kramers de um íon com número ímpar de elétrons; apenas um campo magnético (que quebra $\mathcal{T}$) pode remover a degenerescência de Kramers.

## Conceitos relacionados

Esta aula baseia-se na equação de Dirac, espinores e antipartículas e no teorema de Wigner sobre transformações de simetria. Ela fornece restrições fundamentais para isolantes topológicos, regras de seleção de decaimento de partículas e teoria quântica de campos.
