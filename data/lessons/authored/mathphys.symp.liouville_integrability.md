# Integrabilidade de Liouville-Arnold e toros invariantes

A maioria dos sistemas hamiltonianos com dois ou mais graus de liberdade exibe trajetórias caóticas que vagam por uma superfície de energia. A integrabilidade de Liouville-Arnold caracteriza o regime oposto, de movimento completamente regular: quando um sistema simplético de dimensão $2n$ admite $n$ quantidades conservadas funcionalmente independentes em involução duas a duas, seus conjuntos de nível regulares compactos e conexos são necessariamente toros $n$-dimensionais $T^n$ nos quais a dinâmica se reduz a um enrolamento linear quase-periódico. Esse teorema explica por que o problema de Kepler, os piões de corpo rígido e as redes de Toda podem ser resolvidos por quadraturas.

## Integrais em involução e independência funcional

Uma função suave $F \in C^{\infty}(M)$ é uma **integral primeira** de $H$ quando $\{F, H\} = 0$. Uma coleção $F = (F_1, \dots, F_n)$ com $F_1 = H$ está **em involução** se $\{F_i, F_j\} = 0$ para todos $1 \le i, j \le n$ e é **funcionalmente independente** em um aberto denso se as diferenciais $dF_1, \dots, dF_n$ são linearmente independentes nesse aberto. Em qualquer ponto regular de $F$, o conjunto de nível $M_c = F^{-1}(c)$ é uma subvariedade suave $n$-dimensional cujo espaço tangente $\bigcap_{i=1}^n \ker dF_i$ contém todos os $n$ campos vetoriais hamiltonianos $X_{F_1}, \dots, X_{F_n}$. Como $\omega(X_{F_i}, X_{F_j}) = \{F_i, F_j\} = 0$, o conjunto de nível $M_c$ é uma subvariedade lagrangiana.

## Fluxos hamiltonianos que comutam e a ação em R^n

Como $[X_{F_i}, X_{F_j}] = -X_{\{F_i, F_j\}} = 0$, os $n$ campos vetoriais $X_{F_1}, \dots, X_{F_n}$ comutam dois a dois e formam um referencial global para $TM_c$. Quando uma componente conexa $M_c^0$ de $M_c$ é compacta, todo campo vetorial tangente a $M_c^0$ é completo, de modo que seus fluxos $\phi_{t_1}^1, \dots, \phi_{t_n}^n$ se compõem em uma ação suave transitiva $\Phi \colon \mathbb{R}^n \times M_c^0 \to M_c^0$ definida por $\Phi(t_1, \dots, t_n, x) = (\phi_{t_1}^1 \circ \dots \circ \phi_{t_n}^n)(x)$.

## Retículo de períodos e difeomorfismo para T^n

Fixe um ponto base $x_0 \in M_c^0$. Como $X_{F_1}, \dots, X_{F_n}$ são linearmente independentes em todo ponto de $M_c^0$, a aplicação de órbita $t \mapsto \Phi(t, x_0)$ é um difeomorfismo local de $\mathbb{R}^n$ sobre $M_c^0$, de modo que seu estabilizador $\Gamma = \{t \in \mathbb{R}^n : \Phi(t, x_0) = x_0\}$ é um subgrupo discreto de $\mathbb{R}^n$. Todo subgrupo discreto de $\mathbb{R}^n$ é isomorfo a $\mathbb{Z}^k$ para algum $0 \le k \le n$, o que fornece $M_c^0 \cong \mathbb{R}^n/\Gamma \cong T^k \times \mathbb{R}^{n-k}$. A compacidade de $M_c^0$ força $k = n$, provando que $M_c^0 \cong T^n$ com fluxo linear $\dot{\varphi} = \omega(c)$ nas coordenadas angulares induzidas.

## Definição

Um sistema hamiltoniano $(M^{2n}, \omega, H)$ é **completamente integrável** (no sentido de Liouville) se existem $n$ funções suaves $F_1, \dots, F_n \in C^{\infty}(M)$ tais que:
1. $\{F_i, F_j\} = 0$ para todos $1 \le i, j \le n$ (involução duas a duas),
2. $H = \tilde{H}(F_1, \dots, F_n)$ (tipicamente $F_1 = H$), e
3. $dF_1 \wedge \dots \wedge dF_n \neq 0$ em um subconjunto aberto denso de $M$.

## Teorema

**Teorema de Liouville-Arnold.** Seja $(M^{2n}, \omega, H)$ completamente integrável com integrais $F = (F_1, \dots, F_n)$ e seja $c \in \mathbb{R}^n$ um valor regular de $F$. Se uma componente conexa $M_c^0$ de $F^{-1}(c)$ é compacta, então:
1. $M_c^0$ é uma subvariedade lagrangiana difeomorfa ao $n$-toro $T^n = (\mathbb{R}/2\pi\mathbb{Z})^n$;
2. Existem coordenadas angulares $(\varphi_1, \dots, \varphi_n)$ em $M_c^0$ nas quais o fluxo de $H$ é condicionalmente periódico, $\varphi_i(t) = \varphi_i(0) + \omega_i(c)\,t \pmod{2\pi}$.

## Demonstração

Como $c$ é um valor regular de $F \colon M \to \mathbb{R}^n$, o teorema da função implícita implica que $M_c^0$ é uma subvariedade suave mergulhada de dimensão $2n - n = n$. Para quaisquer $1 \le i, j \le n$, $dF_i(X_{F_j}) = \{F_i, F_j\} = 0$, de modo que cada $X_{F_j}$ é tangente a $M_c^0$. Como $dF_1, \dots, dF_n$ são linearmente independentes em todo $x \in M_c^0$ e $\omega$ é não degenerada, $X_{F_1}(x), \dots, X_{F_n}(x)$ formam uma base de $T_x M_c^0$. Além disso, $\omega(X_{F_i}, X_{F_j}) = \{F_i, F_j\} = 0$, o que prova que $M_c^0$ é lagrangiana.

Em seguida, $[X_{F_i}, X_{F_j}] = -X_{\{F_i, F_j\}} = 0$, de modo que os campos vetoriais comutam dois a dois. A compacidade de $M_c^0$ garante que cada $X_{F_j}$ é completo em $M_c^0$, o que fornece uma ação suave $\mathbb{R}^n$ dada por $\Phi(t, x) = (\phi_{t_1}^1 \circ \dots \circ \phi_{t_n}^n)(x)$. Como $X_{F_1}, \dots, X_{F_n}$ geram $T_x M_c^0$, toda órbita é aberta em $M_c^0$; pela conexidade, há uma única órbita, de modo que a ação é transitiva. Fixe $x_0 \in M_c^0$ e seja $\Gamma = \{t \in \mathbb{R}^n : \Phi(t, x_0) = x_0\}$. Como $d(\Phi(\cdot, x_0))_0$ é um isomorfismo, $\Gamma$ é discreto em $\mathbb{R}^n$, de modo que $\Gamma = \mathbb{Z} e_1 \oplus \dots \oplus \mathbb{Z} e_k$ para vetores linearmente independentes $e_1, \dots, e_k \in \mathbb{R}^n$. Assim, $M_c^0 \cong \mathbb{R}^n/\Gamma \cong T^k \times \mathbb{R}^{n-k}$. A compacidade de $M_c^0$ exige $k = n$, de modo que, escolhendo coordenadas lineares $\varphi \in (\mathbb{R}/2\pi\mathbb{Z})^n$ que correspondam à base do retículo $e_1, \dots, e_n$, cada $X_{F_j}$ se torna constante, logo $\dot{\varphi} = \omega(c)$.

## Exemplo resolvido

Considere dois osciladores harmônicos desacoplados em $\mathbb{R}^4$ com $\omega = dq^1 \wedge dp_1 + dq^2 \wedge dp_2$ e hamiltoniana $H = F_1 + F_2$, em que $F_1 = \frac{1}{2}(p_1^2 + \omega_1^2 (q^1)^2)$ e $F_2 = \frac{1}{2}(p_2^2 + \omega_2^2 (q^2)^2)$ com $\omega_1 = 3$ e $\omega_2 = 5$. Como $F_1$ depende apenas de $(q^1, p_1)$ e $F_2$ apenas de $(q^2, p_2)$, $\{F_1, F_2\} = 0$. Para os valores regulares $c_1 = 18$ e $c_2 = 50$, o conjunto de nível $F^{-1}(18, 50)$ é o produto de duas elipses:
$$\frac{p_1^2}{36} + \frac{(q^1)^2}{4} = 1, \qquad \frac{p_2^2}{100} + \frac{(q^2)^2}{4} = 1,$$
que é um dois-toro compacto $T^2 \subset \mathbb{R}^4$. Suas frequências são $(\omega_1, \omega_2) = (3, 5)$, de modo que a trajetória se fecha após o período $T = 2\pi$ (dando 3 voltas ao redor do primeiro círculo e 5 voltas ao redor do segundo). Se $\omega_2 = \sqrt{2}$, a razão entre as frequências é irracional e toda órbita é densa em $T^2$.

## Contraexemplo

Tanto a compacidade de $M_c^0$ quanto a involução $\{F_i, F_j\} = 0$ são essenciais. Primeiro, para uma partícula livre em $\mathbb{R}^2$ ($2n = 4$) com $F_1 = p_1$ e $F_2 = p_2$, $\{F_1, F_2\} = 0$ e $dF_1 \wedge dF_2 \neq 0$, mas o conjunto de nível $p_1 = c_1, p_2 = c_2$ é o plano não compacto $\mathbb{R}^2$, e não um toro $T^2$. Segundo, para um rotor esférico em $\mathbb{R}^6$ ($n = 3$), as três componentes do momento angular $(L_x, L_y, L_z)$ são conservadas e funcionalmente independentes em órbitas genéricas, mas $\{L_x, L_y\} = L_z \neq 0$; elas não satisfazem a involução e devem ser substituídas por $(H, L^2, L_z)$ para construir três-toros invariantes.

### Erro comum

Um erro frequente é contar quantidades conservadas que não comutam para a integrabilidade de Liouville, como afirmar que $(L_x, L_y, L_z)$ já fornecem três integrais em involução para um problema de força central em $\mathbb{R}^3$. Como $\{L_x, L_y\} = L_z \neq 0$, seus campos vetoriais hamiltonianos não comutam e geram uma ação de $\mathrm{SO}(3)$ em vez de uma ação abeliana de $\mathbb{R}^3$.

## Conceitos relacionados

Esta aula se baseia em colchetes de Poisson e variedades de Poisson e no teorema de Frobenius e distribuições. Ela fornece a base para coordenadas de ação-ângulo e invariantes adiabáticos.
