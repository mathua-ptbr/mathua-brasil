# Adição de momento angular e série de Clebsch-Gordan

Sistemas quânticos físicos combinam rotineiramente múltiplos momentos angulares: elétrons atômicos acoplam o momento angular orbital $\mathbf{L}$ com o spin $\mathbf{S}$ em $\mathbf{J} = \mathbf{L} + \mathbf{S}$; o hélio acopla dois spins eletrônicos em estados singleto e tripleto; núcleos acoplam momentos de núcleons. Como $\hat{\mathbf{J}} = \hat{\mathbf{J}}_1 + \hat{\mathbf{J}}_2$ obedece à álgebra padrão de momento angular, o espaço produto de dimensão $(2j_1 + 1)(2j_2 + 1)$ se decompõe de forma limpa em múltiplos irredutíveis de $j$ total por meio da série de Clebsch-Gordan, com sobreposições de mudança de base chamadas coeficientes de Clebsch-Gordan.

## Regra do triângulo e contagem de estados dos múltiplos

A adição de $j_1$ e $j_2$ produz números quânticos totais $j = |j_1 - j_2|, |j_1 - j_2| + 1, \dots, j_1 + j_2$ em passos inteiros. A contagem total de estados é conservada de forma idêntica: $\sum_{j=|j_1 - j_2|}^{j_1 + j_2}(2j + 1) = (2j_1 + 1)(2j_2 + 1)$.

## Bases acoplada e desacoplada e $\mathbf{J}_1\cdot\mathbf{J}_2$

A base desacoplada $|j_1 m_1; j_2 m_2\rangle$ diagonaliza $\hat{J}_{1z}, \hat{J}_{2z}$, enquanto a base acoplada $|j_1 j_2; j m\rangle$ diagonaliza $\hat{J}^2, \hat{J}_z$ ($m = m_1 + m_2$). Reescrever $\hat{\mathbf{J}}_1\cdot\hat{\mathbf{J}}_2 = \frac{1}{2}(\hat{J}^2 - \hat{J}_1^2 - \hat{J}_2^2)$ torna os acoplamentos spin-órbita e hiperfino imediatamente diagonais na base acoplada.

## Coeficientes de Clebsch-Gordan e singleto/tripleto de dois spins

Os estados acoplados se expandem como $|j, m\rangle = \sum_{m_1+m_2=m} C_{j_1 m_1; j_2 m_2}^{jm}|j_1 m_1; j_2 m_2\rangle$ com $C = 0$ a menos que $m = m_1 + m_2$ e $|j_1 - j_2| \le j \le j_1 + j_2$. Dois spins-1/2 produzem o tripleto simétrico ($s = 1$: $|\uparrow\uparrow\rangle$, $\frac{1}{\sqrt{2}}(|\uparrow\downarrow\rangle + |\downarrow\uparrow\rangle)$, $|\downarrow\downarrow\rangle$) mais o singleto antissimétrico ($s = 0$: $\frac{1}{\sqrt{2}}(|\uparrow\downarrow\rangle - |\downarrow\uparrow\rangle)$).

## Definição

Para momentos angulares que comutam $\hat{\mathbf{J}}_1, \hat{\mathbf{J}}_2$ ($\hat{\mathbf{J}} = \hat{\mathbf{J}}_1 + \hat{\mathbf{J}}_2$, unidade $\mathrm{J\cdot s}$): $j \in \{|j_1 - j_2|, \dots, j_1 + j_2\}$, $\sum_j (2j + 1) = (2j_1 + 1)(2j_2 + 1)$ e
$$\langle j, m|\hat{\mathbf{J}}_1\cdot\hat{\mathbf{J}}_2|j, m\rangle = \frac{\hbar^2}{2}\left[j(j + 1) - j_1(j_1 + 1) - j_2(j_2 + 1)\right].$$

## Dedução

O único estado de topo $|j_1, j_2\rangle$ ($m = j_1 + j_2$) inicia o múltiplo $j = j_1 + j_2$ gerado por $\hat{J}_- = \hat{J}_{1-} + \hat{J}_{2-}$. Em $m = j_1 + j_2 - 1$, a combinação ortogonal inicia $j = j_1 + j_2 - 1$; continuar descendo até $|j_1 - j_2|$ contabiliza todos os $(2j_1 + 1)(2j_2 + 1)$ estados. Elevar ao quadrado $\hat{\mathbf{J}} = \hat{\mathbf{J}}_1 + \hat{\mathbf{J}}_2$ fornece $\hat{\mathbf{J}}_1\cdot\hat{\mathbf{J}}_2 = \frac{1}{2}(\hat{J}^2 - \hat{J}_1^2 - \hat{J}_2^2)$.

## Exemplo resolvido

Um elétron $d$ ($\ell = 2, s = \frac{1}{2}$) tem $\hat{H}_{\text{so}} = A\hat{\mathbf{L}}\cdot\hat{\mathbf{S}}/\hbar^2$ ($A = 0{,}12\,\mathrm{eV}$). Determine os $j$ permitidos, $\Delta E_j$ e a separação.

1. $j \in \{3/2, 5/2\}$ (estados $4 + 6 = 10 = 5 \times 2$).
2. $\ell(\ell+1) + s(s+1) = 6{,}75 \implies \Delta E_{5/2} = \frac{0{,}12}{2}(8{,}75 - 6{,}75) = +0{,}12\,\mathrm{eV}$ e $\Delta E_{3/2} = \frac{0{,}12}{2}(3{,}75 - 6{,}75) = -0{,}18\,\mathrm{eV}$. Separação: $0{,}30\,\mathrm{eV} = \frac{5}{2}A$; verifique $6(0{,}12) + 4(-0{,}18) = 0$.

## Casos limites e validade

Quando $j_2 = 0$, ocorre apenas $j = j_1$ com $C = 1$. Quando $j_1, j_2 \gg 1$, $|j_1 - j_2| \le j \le j_1 + j_2$ corresponde à adição vetorial clássica. Em campos magnéticos intensos (regime de Paschen-Back), o acoplamento Zeeman domina sobre $\hat{\mathbf{L}}\cdot\hat{\mathbf{S}}$ e favorece a base desacoplada $|m_\ell, m_s\rangle$.

### Erro comum

Os estudantes frequentemente avançam $j$ de $\frac{1}{2}$ em vez de 1 entre $|j_1 - j_2|$ e $j_1 + j_2$ (por exemplo, $1 \otimes 1$ fornece APENAS $j = 0, 1, 2$, nunca $\frac{1}{2}$ ou $\frac{3}{2}$) ou supõem que os estados desacoplados $|m_1, m_2\rangle$ são autovetores de $\hat{J}^2$.

## Conceitos relacionados

Esta aula se baseia em Spin meio e matrizes de Pauli e Álgebra do momento angular orbital. Ela leva diretamente a Partículas idênticas, bósons, férmions e exclusão de Pauli, Emaranhamento quântico e desigualdades de Bell e Operadores tensoriais esféricos e o teorema de Wigner-Eckart.
