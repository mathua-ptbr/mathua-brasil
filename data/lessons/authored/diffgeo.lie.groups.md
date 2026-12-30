# Grupos de Lie abstratos

Um grupo de Lie é simultaneamente uma variedade diferenciável e um grupo com operações diferenciáveis. As translações à esquerda trivializam seu fibrado tangente e fazem com que a estrutura local seja determinada pela álgebra de Lie na identidade.

## Definição

Um grupo de Lie é uma variedade diferenciável $G$ com uma estrutura de grupo tal que a multiplicação $m:G\times G\to G$, $(g,h)\mapsto gh$, e a inversão $\iota:G\to G$, $g\mapsto g^{-1}$, são aplicações diferenciáveis. O elemento neutro é denotado por $e$. Para um subgrupo fechado $H\subseteq G$, o quociente $G/H$ carrega uma estrutura de variedade diferenciável quando $H$ é fechado e $G$ age transitivamente sobre ele. Um homomorfismo de grupos de Lie é um homomorfismo de grupos diferenciável; um isomorfismo de grupos de Lie é um homomorfismo diferenciável com inverso diferenciável. Exemplos incluem $(\mathbb R^n,+)$, $S^1=\mathrm{SO}(2)$, os toros $T^n=(S^1)^n$, produtos de grupos de Lie e os grupos matriciais clássicos.

## Teorema e demonstração

**Teorema.** Todo grupo de Lie é homogêneo sob translações à esquerda: $L_g:G\to G$, $x\mapsto gx$, é um difeomorfismo e $L_g(e)=g$. O fibrado tangente é trivial via translações à esquerda, $TG\cong G\times\mathfrak g$ com $\mathfrak g=T_eG$. Se $G^0$ é a componente da identidade, então $G^0$ é um subgrupo normal aberto e todo grupo de Lie conexo é gerado por qualquer vizinhança da identidade. Para um subgrupo de Lie fechado $H\subseteq G$, o espaço homogêneo $G/H$ é uma variedade diferenciável de dimensão $\dim G-\dim H$. Um homomorfismo de grupos de Lie sobrejetor com núcleo discreto é uma aplicação de recobrimento.

**Esboço da demonstração.** O fato de a multiplicação e a inversão serem diferenciáveis torna $L_g$ e $R_g$ difeomorfismos, pois $L_g^{-1}=L_{g^{-1}}$. Calcular $d(L_g)_e$ identifica $T_gG$ com $T_eG=\mathfrak g$ de modo diferenciável, fornecendo a trivialização global. A componente da identidade é aberta porque os grupos de Lie são localmente euclidianos e existem vizinhanças conexas em torno de cada ponto; ela é normal porque a conjugação por qualquer elemento é um homeomorfismo que fixa $e$ e, portanto, preserva a componente da identidade. Um grupo conexo é gerado por qualquer vizinhança $U$ de $e$: o subgrupo gerado por $U$ é aberto, e suas classes laterais particionam $G$ em conjuntos abertos e fechados, de modo que a conexidade força uma única classe lateral. Para um subgrupo fechado $H$, o quociente $G/H$ é uma variedade diferenciável porque a aplicação quociente é uma submersão e admite seções diferenciáveis locais construídas a partir de cartas adaptadas a $H$; sua dimensão é a diferença das dimensões. Um homomorfismo com núcleo discreto tem diferencial invertível em todo ponto, pois o núcleo do diferencial é a álgebra de Lie do núcleo, que é nula; o teorema da função inversa o torna um difeomorfismo local e, portanto, uma aplicação de recobrimento.

## Exemplo resolvido

O toro $T^2=S^1\times S^1$ tem dimensão 2 e é abeliano. O quociente de $\mathrm{SO}(3)$ por $\mathrm{SO}(2)$ tem dimensão
$$\dim\mathrm{SO}(3)-\dim\mathrm{SO}(2)=3-1=2,$$
e de fato $\mathrm{SO}(3)/\mathrm{SO}(2)\cong S^2$. O grupo $\mathrm{SU}(2)$ é simplesmente conexo, de dimensão 3, e recobre duplamente $\mathrm{SO}(3)$ com núcleo $\{\pm I\}$. O produto $\mathrm{SO}(3)\times T^2$ tem dimensão $3+2=5$.

## Contraexemplo

Seja $H$ um subgrupo a um parâmetro de inclinação irracional de $T^2$, $H=\{(\theta,\alpha\theta):\theta\in\mathbb R\}$ com $\alpha$ irracional. Seu fecho é todo o $T^2$, e o quociente $T^2/H$ com a topologia quociente tem abertos triviais porque as órbitas são densas; ele não é uma variedade de Hausdorff. Assim, a hipótese de que $H$ seja fechado é essencial para que $G/H$ seja uma variedade diferenciável. O quociente por um subgrupo não fechado pode não separar pontos.

## Erros comuns

Todo grupo de Lie conexo é gerado por uma vizinhança da identidade, mas uma vizinhança não é o grupo inteiro; a topologia global, como $\pi_1$, sobrevive à estrutura local. Além disso, nem todo grupo abstrato com estrutura de variedade é um grupo de Lie, a menos que a multiplicação e a inversão sejam diferenciáveis, e os quocientes exigem subgrupos fechados para serem variedades.

## Conceitos relacionados

Baseia-se em grupos de Lie matriciais e espaços topológicos. Conduz à aplicação exponencial, aos homomorfismos de Lie, aos teoremas de Lie e aos espaços homogêneos.
