# Os três teoremas de Lie

Os três teoremas de Lie conectam álgebras de Lie de dimensão finita, grupos de Lie simplesmente conexos e grupos de Lie conexos arbitrários. Eles tornam a teoria de Lie uma equivalência de categorias locais e classificam os grupos conexos a menos de quociente por subgrupos centrais discretos.

## Definição

Uma álgebra de Lie real de dimensão finita $\mathfrak g$ é um espaço vetorial real de dimensão finita com um colchete bilinear alternado que satisfaz a identidade de Jacobi. Os três teoremas de Lie, na numeração moderna, afirmam:
(1) toda álgebra de Lie de dimensão finita $\mathfrak g$ é a álgebra de Lie de um único grupo de Lie simplesmente conexo $\widetilde G$;
(2) se $G$ é simplesmente conexo, todo homomorfismo de álgebras de Lie $\mathfrak g\to\mathfrak h$ se integra de modo único a um homomorfismo de grupos de Lie $G\to H$;
(3) todo grupo de Lie conexo $G$ é isomorfo a um quociente $\widetilde G/N$ de seu recobrimento universal simplesmente conexo por um subgrupo central discreto $N$.
Os enunciados supõem álgebras de Lie reais de dimensão finita e grupos de Lie suaves; as versões complexas são obtidas por restrição dos escalares.

## Teorema e demonstração

**Teorema.** O funtor de Lie dá uma equivalência entre álgebras de Lie reais de dimensão finita e grupos de Lie simplesmente conexos, com inversa dada pela construção do terceiro teorema de Lie. Para uma álgebra de Lie $\mathfrak g$ de dimensão $n$ e um ideal $\mathfrak h$ de dimensão $k$, a álgebra de Lie quociente $\mathfrak g/\mathfrak h$ se integra a um grupo de Lie quociente de dimensão $n-k$. Todo grupo de Lie conexo com álgebra de Lie $\mathfrak g$ é um quociente $\widetilde G/N$, em que $N$ é um subgrupo central discreto contido no centro de $\widetilde G$; os possíveis grupos conexos com uma álgebra de Lie fixada são classificados por subgrupos do centro do recobrimento universal. Um colchete de Lie em um espaço vetorial de dimensão $n$ é especificado por constantes de estrutura $C^k{}_{ij}$ que satisfazem a antissimetria e a identidade de Jacobi, com $n^3$ posições brutas antes da antissimetria.

**Esboço da demonstração.** Para o terceiro teorema de Lie, constrói-se um grupo de Lie local em uma vizinhança de 0 em $\mathfrak g$ usando a série de Baker-Campbell-Hausdorff, que converge perto da origem e satisfaz os axiomas de grupo local por causa da identidade de Jacobi. Esse grupo local pode ser globalizado pela construção padrão de monodromia ou de Frobenius no espaço de caminhos em $\mathfrak g$ a menos de homotopia localmente plana, produzindo um grupo de Lie simplesmente conexo $\widetilde G$ com álgebra de Lie $\mathfrak g$. A unicidade decorre de que, em um domínio simplesmente conexo, um homomorfismo local se estende de modo único por levantamento de caminhos. Para o segundo teorema, a mesma aplicação local de BCH fornece um homomorfismo local em uma vizinhança da identidade em $G$, e a conexidade simples elimina a monodromia, de modo que ele se estende globalmente; a unicidade decorre da geração por qualquer vizinhança. Para o terceiro teorema, o recobrimento universal $\widetilde G\to G$ de um grupo de Lie conexo tem núcleo igual a $\pi_1(G)$, que é discreto; como a aplicação de recobrimento é um homomorfismo de grupos, seu núcleo é normal e, por ser discreto, está contido no centro do grupo conexo $\widetilde G$. A fórmula da dimensão do quociente é o teorema do posto e da nulidade para álgebras de Lie e variedades. A contagem das constantes de estrutura decorre de que um colchete é determinado por seus valores nos pares da base.

## Exemplo resolvido

A álgebra de Lie abeliana $\mathbb R^n$ se integra ao grupo simplesmente conexo $(\mathbb R^n,+)$ de dimensão $n$. O quociente pelo reticulado $\mathbb Z^n$ dá o toro $T^n$; o quociente de $\mathbb R$ por $2\mathbb Z$ dá uma circunferência de comprimento 2, isomorfa a $S^1$ como grupo de Lie. A álgebra de Lie $\mathfrak{sl}(2,\mathbb R)$ tem dimensão 3 e se integra ao recobrimento universal simplesmente conexo de $\mathrm{SL}(2,\mathbb R)$. Para um ideal de dimensão 2 em uma álgebra de Lie de dimensão 5, a álgebra de Lie quociente tem dimensão $5-2=3$. Em um espaço vetorial de dimensão 3, um arranjo bruto de colchetes tem $3^3=27$ posições antes de a antissimetria impor relações.

## Contraexemplo

A mesma álgebra de Lie pode se integrar a grupos de Lie conexos não isomorfos. A álgebra de Lie abeliana $\mathbb R$ é a álgebra de Lie tanto de $\mathbb R$ quanto de $S^1$, e a álgebra de Lie $\mathfrak{su}(2)\cong\mathfrak{so}(3)$ se integra tanto ao grupo simplesmente conexo $\mathrm{SU}(2)$ quanto ao quociente $\mathrm{SO}(3)$. Assim, a unicidade no terceiro teorema de Lie exige que o grupo seja simplesmente conexo, e um homomorfismo de álgebras de Lie pode se integrar no recobrimento universal sem descer a um quociente não trivial.

## Erros comuns

Os teoremas de Lie não afirmam que todo grupo de Lie conexo é simplesmente conexo; quocientes por subgrupos centrais discretos são comuns. A numeração dos três teoremas varia entre os livros-texto, de modo que se deve enunciar o conteúdo em vez de confiar apenas no numeral. Além disso, integrar um homomorfismo de álgebras de Lie em um grupo quociente exige compatibilidade com o núcleo do recobrimento, e não apenas sua existência no recobrimento universal.

## Conceitos relacionados

Baseia-se em homomorfismos de Lie e álgebras de Lie. Conduz à classificação dos grupos de Lie compactos, à teoria de representações e aos espaços homogêneos.
