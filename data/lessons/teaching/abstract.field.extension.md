# Extensões de Corpos

**Extensão de corpos:** $K/F$ adjunta novos elementos a $F$ mantendo as operações de corpo. O grau $[K:F]$ é a dimensão de $K$ como espaço vetorial sobre $F$, ele mede o quanto foi adicionado.

## Resolvido: [Q(√2):Q] = 2

Construa $\mathbb Q(\sqrt2)$:
1. Adjunte $\sqrt2$: os elementos são $a + b\sqrt2$ com $a, b \in \mathbb Q$.
2. $\{1, \sqrt2\}$ é linearmente independente sobre $\mathbb Q$ ($\sqrt2$ é irracional).
3. Base de tamanho 2: o grau é 2, coincidindo com o polinômio minimal $x^2 - 2$.

Assim, o grau é igual ao grau do polinômio minimal: adjuntar uma raiz custa exatamente essa dimensão.

## Resolvido: decompor x^2 - 2 não custa nada extra

Decomponha $x^2 - 2$ sobre $\mathbb Q$:
1. As raízes são $\pm\sqrt2$; adjuntar $\sqrt2$ obtém $-\sqrt2$ de graça.
2. Logo $\mathbb Q(\sqrt2)$ já contém ambas as raízes: é o corpo de decomposição.
3. Grau 2 no total, nenhuma torre é necessária quando uma raiz arrasta a outra.

Assim, corpos de decomposição podem coincidir com extensões simples; o grau conta apenas as direções novas distintas.

## Torres se multiplicam

$[K:\mathbb Q] = [K:F][F:\mathbb Q]$: os graus se multiplicam ao longo das torres. $\mathbb Q(\sqrt2, \sqrt3)$ tem grau $2 \cdot 2 = 4$, dois passos quadráticos independentes.
