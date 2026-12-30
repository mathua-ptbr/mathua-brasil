# Inércia e a primeira lei de Newton

O atrito cotidiano faz com que objetos em movimento retilíneo parem, criando a falsa impressão de que é necessária uma força contínua para manter um corpo em movimento. Galileu e Newton derrubaram essa intuição: na ausência de interação externa resultante, um corpo mantém velocidade constante para sempre — seja em repouso, seja deslizando a velocidade constante ao longo de uma linha reta. A primeira lei de Newton faz muito mais do que enunciar o caso especial $\mathbf{F} = \mathbf{0}$ da segunda lei: ela define a classe de referenciais inerciais nos quais as leis da dinâmica newtoniana assumem sua forma canônica, sem forças fictícias.

## Definição

Um referencial $S$ é inercial se toda partícula livre (aquela sujeita a força externa resultante nula, $\sum \mathbf{F}_{\text{ext}} = \mathbf{0}$) se move com velocidade constante $\mathbf{v} = \text{const}$ (aceleração nula $\mathbf{a} = \mathbf{0}$). A força $\mathbf{F}$ tem dimensão $[M][L][T]^{-2}$ e unidade SI newton ($\text{N} = \text{kg}\cdot\text{m/s}^2$). A inércia é a resistência intrínseca de um corpo a variações de velocidade, quantificada por sua massa inercial $m > 0$ ($\text{kg}$, dimensão $[M]$). O equilíbrio de translação ocorre sempre que $\sum \mathbf{F} = \mathbf{0}$, o que vale tanto para um corpo em repouso ($\mathbf{v} = \mathbf{0}$) quanto para um corpo em movimento retilíneo uniforme ($\mathbf{v} = \mathbf{v}_0 \neq \mathbf{0}$).

## Referenciais inerciais e movimento livre de forças

Como qualquer referencial $S'$ que se move com velocidade constante $\mathbf{V}$ em relação a um referencial inercial $S$ preserva $\mathbf{a}' = \mathbf{a} = \mathbf{0}$, os referenciais inerciais formam uma família infinita conectada por transformações de Galileu. Por outro lado, um elevador em aceleração ou um carrossel em rotação é não inercial: um disco livre solto sobre um prato giratório parece curvar-se lateralmente, apesar de a força horizontal real ser nula, sinalizando que o próprio referencial acelera.

## Equilíbrio de translação e forças que se equilibram

Quando várias forças concorrentes $\mathbf{F}_1, \mathbf{F}_2, \dots, \mathbf{F}_k$ atuam sobre uma partícula que se move com velocidade constante em um referencial inercial, a primeira lei de Newton exige que cada componente cartesiana se anule separadamente:
$$\sum_{i=1}^{k} F_{ix} = 0, \qquad \sum_{i=1}^{k} F_{iy} = 0, \qquad \sum_{i=1}^{k} F_{iz} = 0.$$
Assim, qualquer força de equilíbrio desconhecida fica unicamente determinada pelo negativo da soma vetorial de todas as outras forças: $\mathbf{F}_{\text{bal}} = -\sum_{i=1}^{k-1} \mathbf{F}_i$.

## Distinguir força resultante nula de movimento nulo

Um teste operacional comum da primeira lei de Newton compara duas partículas com velocidades diferentes: um trenó de carga puxado sobre o gelo a $v = 8\text{ m/s}$ constante contra $120\text{ N}$ de atrito cinético experimenta exatamente a mesma força resultante nula que um trenó parado sem nenhum puxão. Velocidade constante implica força resultante nula, independentemente de quão grande seja a velocidade.

## Dedução

Suponha que uma partícula esteja isolada, longe de toda outra matéria, de modo que $\mathbf{F}_{\text{net}} = \mathbf{0}$ em um referencial inercial $S$, resultando em $\mathbf{r}(t) = \mathbf{r}_0 + \mathbf{v}_0 t$. Agora transforme para um segundo referencial $S'$ que se move com movimento de translação arbitrário $\mathbf{R}(t)$ em relação a $S$, de modo que $\mathbf{r}'(t) = \mathbf{r}(t) - \mathbf{R}(t)$. Derivando duas vezes, obtém-se $\ddot{\mathbf{r}}' = -\ddot{\mathbf{R}}(t)$. Portanto, a partícula livre obedece à primeira lei de Newton ($\ddot{\mathbf{r}}' = \mathbf{0}$) em $S'$ se e somente se $\ddot{\mathbf{R}}(t) = \mathbf{0}$, ou seja, $\mathbf{R}(t) = \mathbf{R}_0 + \mathbf{V}t$ com $\mathbf{V}$ constante. Isso prova a equivalência entre a primeira lei de Newton e a invariância de Galileu entre referenciais.

## Exemplo resolvido

Um drone de inspeção autônomo cruza horizontalmente com velocidade constante $\mathbf{v} = (12, 0, 0)\text{ m/s}$ em ar parado (um referencial inercial com $+x$ para frente e $+y$ para cima). Três forças atuam sobre o drone: a gravidade $\mathbf{W} = (0, -45, 0)\text{ N}$, o arrasto aerodinâmico $\mathbf{F}_d = (-18, 0, 0)\text{ N}$ e o empuxo dos rotores $\mathbf{T} = (T_x, T_y, 0)\text{ N}$. Determine $T_x$, $T_y$ e o módulo do empuxo.

Como a velocidade é constante, $\mathbf{a} = \mathbf{0}$ e a primeira lei de Newton exige $\sum F_x = 0$ e $\sum F_y = 0$. Ao longo de $x$: $T_x - 18 = 0 \implies T_x = 18\text{ N}$. Ao longo de $y$: $T_y - 45 = 0 \implies T_y = 45\text{ N}$. O módulo do empuxo é
$$\|\mathbf{T}\| = \sqrt{18^2 + 45^2} = \sqrt{324 + 2025} = \sqrt{2349} \approx 48,47\text{ N}.$$
Verificação dimensional: cada termo tem unidade SI $\text{N} = \text{kg}\cdot\text{m/s}^2$, compatível com $\|\mathbf{T}\|$.

## Casos limites e validade

Se o arrasto se anula ($F_d \to 0$), o empuxo horizontal $T_x \to 0$, mesmo que o drone continue cruzando a $12\text{ m/s}$ para sempre. Se o drone for observado, em vez disso, de um caminhão que acelera para frente com $a_0$, um objeto livre acelera para trás com $-a_0$, logo o caminhão não é um referencial inercial. Na superfície da Terra, o referencial do laboratório é apenas aproximadamente inercial, pois a rotação planetária introduz pequenas acelerações de Coriolis e centrífuga da ordem de $0,03\text{ m/s}^2$ ou menos.

### Erro comum

Os estudantes frequentemente supõem que é necessária uma força resultante para frente para manter uma velocidade constante para frente, ou concluem que um empuxo maior que o arrasto é necessário para cruzar a $12\text{ m/s}$. Empuxo em excesso produz aceleração; velocidade de cruzeiro constante exige que o empuxo seja exatamente igual ao arrasto.

## Conceitos relacionados

Esta aula se apoia na velocidade relativa e nos referenciais de Galileu. Ela leva diretamente à segunda lei de Newton e à equação do movimento, e contrasta com referenciais em rotação e forças fictícias.
