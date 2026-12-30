# Espalhamento unidimensional e matrizes de transferência

Resolver uma única barreira de potencial exige compatibilizar quatro equações de contorno, enquanto super-redes de semicondutores com múltiplas camadas, diodos de tunelamento ressonante e espelhos de Bragg ópticos encadeiam dezenas de barreiras. Duas ferramentas matriciais $2\times 2$ organizam de forma limpa o espalhamento unidimensional arbitrário: a matriz de espalhamento (matriz $S$) mapeia amplitudes de onda incidentes em amplitudes emergentes, enquanto a matriz de transferência (matriz $M$) propaga amplitudes da esquerda para a direita, de modo que barreiras em cascata simplesmente se multiplicam: $M_{\text{tot}} = M_N \cdots M_2 M_1$. A conservação do fluxo e a simetria de reversão temporal restringem fortemente ambas as matrizes.

## Matriz de espalhamento e unitariedade ($S^\dagger S = I$)

Com $\psi = A e^{ikx} + B e^{-ikx}$ à esquerda e $F e^{ikx} + G e^{-ikx}$ à direita, $S = \begin{pmatrix} r_L & t_R \\ t_L & r_R \end{pmatrix}$ mapeia as amplitudes incidentes $(A, G)^T$ nas amplitudes emergentes $(B, F)^T$. A conservação do fluxo $|A|^2 + |G|^2 = |B|^2 + |F|^2$ impõe a unitariedade $S^\dagger S = I$, de modo que $|r_L|^2 + |t_L|^2 = 1$ e $r_L^* t_R + t_L^* r_R = 0$.

## Composição da matriz de transferência e determinante

A matriz de transferência mapeia as amplitudes à esquerda $(A, B)^T$ nas amplitudes à direita $(F, G)^T$: $\binom{F}{G} = M\binom{A}{B}$. Encadear barreiras ao longo de um trecho livre $d$ multiplica $M_{\text{tot}} = M_2 P(d) M_1$ com $P(d) = \mathrm{diag}(e^{ikd}, e^{-ikd})$. Números de onda assintóticos iguais impõem $\det M = 1$, $M_{22} = M_{11}^*$ e $M_{21} = M_{12}^*$.

## Conversão entre observáveis da matriz $M$ e da matriz $S$

Fazendo $G = 0$ (apenas incidência pela esquerda) obtém-se $t_L = 1/M_{22}$ e $r_L = -M_{21}/M_{22}$, o que dá $T = 1/|M_{22}|^2 = 1/(1 + |M_{21}|^2)$ e $R = |M_{21}|^2/|M_{22}|^2$. A ressonância $T = 1$ ocorre algebricamente sempre que $M_{21} = 0$.

## Definição

Para um potencial real localizado com número de onda assintótico igual $k = \sqrt{2mE}/\hbar > 0$ ($\mathrm{m^{-1}}$), as matrizes adimensionais $2\times 2$ $S$ e $M$ obedecem
$$\begin{pmatrix} B \\ F \end{pmatrix} = \begin{pmatrix} r_L & t_R \\ t_L & r_R \end{pmatrix}\begin{pmatrix} A \\ G \end{pmatrix}, \qquad \begin{pmatrix} F \\ G \end{pmatrix} = \begin{pmatrix} M_{11} & M_{12} \\ M_{21} & M_{22} \end{pmatrix}\begin{pmatrix} A \\ B \end{pmatrix},$$
com $S^\dagger S = I$, $S^T = S$ ($t_L = t_R = t$), $\det M = 1$, $T = 1/|M_{22}|^2$ e $R = |M_{21}|^2/|M_{22}|^2$.

## Dedução

Fazendo $A = 1, G = 0, B = r_L, F = t_L$ em $\binom{F}{G} = M\binom{A}{B}$ obtém-se $0 = M_{21} + M_{22}r_L \implies r_L = -M_{21}/M_{22}$ e $t_L = M_{11} + M_{12}r_L = (\det M)/M_{22}$. A constância do wronskiano $W(\psi_1, \psi_2) = \text{const}$ iguala $2ik(A_1 B_2 - B_1 A_2) = 2ik(F_1 G_2 - G_1 F_2)$, provando $\det M = 1$ e $t_L = 1/M_{22}$. A conservação do fluxo $|A|^2 - |B|^2 = |F|^2 - |G|^2$ dá $|M_{22}|^2 - |M_{21}|^2 = 1$, garantindo $R + T = (|M_{21}|^2 + 1)/|M_{22}|^2 = 1$.

## Exemplo resolvido

Uma barreira delta tem matriz de transferência $M = \begin{pmatrix} 1 - 2i & -2i \\ 2i & 1 + 2i \end{pmatrix}$. Verifique $\det M = 1$ e calcule $T$, $R$ e $t_L$.

1. Determinante: $(1 - 2i)(1 + 2i) - (-2i)(2i) = 5 - 4 = 1$.
2. Probabilidades: $|M_{22}|^2 = 1 + 4 = 5 \implies T = 1/5 = 0,20$ e $R = 4/5 = 0,80$. Verificação do fluxo: $R + T = 1$.
3. Amplitude: $t_L = 1/(1 + 2i) = (1 - 2i)/5$ com $|t_L|^2 = 0,20$.

## Casos limites e validade

Para $V \equiv 0$, $M = I$ dá $T = 1$ e $R = 0$. Quando $|M_{21}| \to \infty$, $T \to 0$ e $R \to 1$. Em cristais periódicos, as bandas de energia de Bloch permitidas satisfazem $|\mathrm{Tr}(M_{\text{cell}})| \le 2$, enquanto $|\mathrm{Tr}(M_{\text{cell}})| > 2$ forma lacunas de banda. Potenciais complexos absorventes quebram a unitariedade ($S^\dagger S < I$).

### Erro comum

Os estudantes frequentemente multiplicam matrizes $S$ diretamente para combinar duas barreiras ($S_{\text{tot}} \neq S_2 S_1$). As múltiplas reflexões internas invalidam a multiplicação de matrizes $S$; converta sempre para matrizes $M$, multiplique $M_2 P(d) M_1$ e converta de volta para $S$.

## Conceitos relacionados

Esta aula se apoia em Barreiras de potencial e tunelamento quântico e em Multiplicação de matrizes. Ela prepara o terreno para Teoria do espalhamento, operadores de onda de Moller e matriz S.
