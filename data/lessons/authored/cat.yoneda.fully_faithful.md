# Imersão de Yoneda plenamente fiel

A imersão de Yoneda é o protótipo de um funtor plenamente fiel: ela fornece uma bijeção entre morfismos na categoria original e transformações naturais entre pré-feixes representáveis. A plenitude e fidelidade é a metade não trivial do lema de Yoneda e é a forma categórica da representação de Cayley. Esta aula demonstra a plenitude e fidelidade, calcula-a em categorias finitas e grupos e relaciona-a a funtores plenamente fiéis entre categorias discretas.

## Definição e notação

Um funtor $F:\mathcal{C}\to\mathcal{D}$ é **plenamente fiel** quando, para todo par de objetos $x,y$, a aplicação $F_{x,y}:\operatorname{Hom}_{\mathcal{C}}(x,y)\to\operatorname{Hom}_{\mathcal{D}}(F(x),F(y))$ é bijetora. A imersão de Yoneda $y:\mathcal{C}\to[\mathcal{C}^{\mathrm{op}},\mathbf{Set}]$ envia $A$ a $\operatorname{Hom}(-,A)$ e é plenamente fiel.

## Imersão de Yoneda plenamente fiel em hom-conjuntos

Como a imersão de Yoneda é plenamente fiel, as transformações naturais $y(A)\Rightarrow y(B)$ estão em bijeção com os morfismos $A\to B$. Em uma categoria finita com $n$ objetos, $k$ endomorfismos em cada objeto e $m$ morfismos entre quaisquer dois objetos distintos, escolher objetos distintos $A$ e $B$ fornece exatamente $m$ transformações naturais de $y(A)$ para $y(B)$. Esta é uma verificação finita direta da plenitude e fidelidade.

## Funtors plenamente fiéis entre categorias discretas

Um funtor entre categorias discretas é plenamente fiel se e somente se é injetor sobre os objetos. A fidelidade é automática em categorias discretas porque os hom-conjuntos têm no máximo um elemento, e a plenitude proíbe mapear dois objetos-fonte distintos para o mesmo objeto-alvo, pois então o hom-conjunto vazio entre eles teria de ser mapeado sobre um hom-conjunto identidade unitário no alvo. Assim, os funtores plenamente fiéis de uma categoria discreta com $n$ objetos para uma categoria discreta com $m$ objetos contam as injeções de um conjunto de $n$ elementos em um conjunto de $m$ elementos.

## Funtors plenamente fiéis entre grupos

Considere um grupo cíclico como uma categoria com um único objeto. Um funtor entre categorias de grupo com um único objeto é um homomorfismo de grupos e é plenamente fiel exatamente quando o homomorfismo é injetor, pois o único hom-conjunto é o grupo inteiro e a bijetividade sobre esse hom-conjunto é a injetividade. Um homomorfismo injetor do grupo cíclico de ordem $m$ para o grupo cíclico de ordem $n$ existe exatamente quando $m$ divide $n$, e então seu gerador pode ser mapeado para qualquer elemento de ordem $m$ no grupo-alvo, dando a função totiente de Euler $\varphi(m)$ funtores.

## Teorema e esboço de prova

**Teorema.** A imersão de Yoneda é plenamente fiel: a aplicação $\operatorname{Hom}(A,B)\to\operatorname{Nat}(y(A),y(B))$ dada pela pós-composição é uma bijeção.

- Prova. Dado $f:A\to B$, defina a transformação natural $y(f)$ com componente em $X$ enviando $g:X\to A$ a $f\circ g:X\to B$. A associatividade da composição fornece a naturalidade. Para a injetividade, se $y(f)=y(f')$, então avaliando em $X=A$ sobre $1_A$ obtém-se $f=f'$. Para a sobrejetividade, seja $\alpha:y(A)\Rightarrow y(B)$ uma transformação natural e defina $f=\alpha_A(1_A)\in\operatorname{Hom}(A,B)$. Para qualquer $g:X\to A$, o quadrado de naturalidade para $g$ fornece $\alpha_X\circ y(A)(g)=y(B)(g)\circ\alpha_A$. Como $y(A)(g)(1_A)=1_A\circ g=g$ e $y(B)(g)(f)=f\circ g$, avaliando em $1_A$ obtém-se $\alpha_X(g)=f\circ g$. Assim, $\alpha=y(f)$.

## Exemplo resolvido

Em uma categoria finita com 5 objetos, 2 endomorfismos em cada objeto e 3 morfismos entre objetos distintos, as transformações naturais de y(A) para y(B), com A e B distintos, são em número de 3. Os funtores plenamente fiéis de uma categoria discreta com 3 objetos para uma categoria discreta com 5 objetos são em número de $5\cdot4\cdot3=60$. Os funtores plenamente fiéis do grupo cíclico $C_3$ para $C_6$ são em número de $\varphi(3)=2$, correspondendo a enviar o gerador para qualquer um dos elementos de ordem 3 em $C_6$.

## Contraexemplo e erro comum

Um funtor plenamente fiel não precisa ser injetor sobre os objetos quando objetos distintos são isomorfos. Por exemplo, seja $\mathcal{C}$ o grupóide conexo com dois objetos $x,y$ e exatamente um morfismo em cada hom-conjunto, de modo que os morfismos $x\to y$ e $y\to x$ são isomorfismos inversos. Seja $\mathcal{S}$ a categoria com um único objeto contendo apenas seu morfismo identidade. O funtor que envia tanto $x$ quanto $y$ ao único objeto e ambos os isomorfismos à identidade é plenamente fiel porque induz bijeções em cada hom-conjunto, mas identifica dois objetos distintos. Funtors plenamente fiéis refletem isomorfismos a menos de isomorfismo, mas são injetores sobre os objetos apenas a menos de isomorfismo.

### Erro comum

Um erro comum é acreditar que um funtor plenamente fiel deve ser injetor sobre os objetos. O exemplo de dois objetos isomorfos mapeados para um representante mostra que funtores plenamente fiéis precisam apenas refletir isomorfismos; a própria imersão de Yoneda $y$ é injetora sobre os objetos porque os hom-conjuntos $y(A)(A)$ e $y(A)(B)$ têm restrições de contradomínio diferentes, de modo que a igualdade $y(A)=y(B)$ força $A=B$.

## Conceitos relacionados

Esta aula baseia-se na imersão de Yoneda e em funtores plenos e fiéis. Ela conduz a equivalências de categorias, à imersão de Cayley e à imersão de qualquer categoria em pré-feixes.
