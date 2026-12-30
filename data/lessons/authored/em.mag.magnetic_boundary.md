# Condições de contorno magnetostáticas entre meios

Quando um campo magnético atravessa a interface entre dois materiais de permeabilidades magnéticas diferentes — como um núcleo de transformador de ferro encontrando um entreferro de ar ou uma blindagem supercondutora fazendo fronteira com o vácuo — correntes superficiais ligadas fazem as linhas de campo magnético se curvar acentuadamente. Assim como caixas gaussianas e laços amperianos fixaram os saltos eletrostáticos através de dielétricos, aplicar $\nabla\cdot\mathbf{B} = 0$ e $\nabla\times\mathbf{H} = \mathbf{J}_f$ através de uma interface estabelece condições exatas de salto para a componente normal de $\mathbf{B}$ e a componente tangencial de $\mathbf{H}$. Essas regras governam a blindagem magnética, o direcionamento do fluxo em entreferros e o casamento de contorno óptico.

## Continuidade do campo magnético normal através de uma interface

Como monopolos magnéticos não existem ($\oint \mathbf{B}\cdot d\mathbf{A} = 0$), a componente de $\mathbf{B}$ normal a qualquer fronteira entre o meio 1 e o meio 2 é sempre estritamente contínua, mesmo que uma corrente superficial livre flua na interface:
$$B_{2\perp} = B_{1\perp}.$$
Em meios lineares ($\mathbf{B} = \mu\mathbf{H}$), isso força a componente normal de $\mathbf{H}$ a saltar inversamente com a permeabilidade:
$$\mu_2 H_{2\perp} = \mu_1 H_{1\perp} \implies H_{2\perp} = \frac{\mu_{r1}}{\mu_{r2}} H_{1\perp}.$$

## Salto de H tangencial através de uma corrente superficial livre

Aplicar a lei de Ampère para $\mathbf{H}$ a um pequeno laço que atravessa a interface (com vetor unitário normal $\hat{\mathbf{n}}$ apontando do meio 1 para o meio 2) mostra que a componente tangencial de $\mathbf{H}$ salta por qualquer densidade de corrente superficial livre $\mathbf{K}_f$ na fronteira:
$$\hat{\mathbf{n}} \times (\mathbf{H}_2 - \mathbf{H}_1) = \mathbf{K}_f \implies H_{2\parallel} - H_{1\parallel} = K_{f,\perp}.$$
Em uma interface livre de corrente ($\mathbf{K}_f = \mathbf{0}$), $\mathbf{H}_\parallel$ é contínuo ($\mathbf{H}_{2\parallel} = \mathbf{H}_{1\parallel}$), então $\mathbf{B}$ tangencial salta proporcionalmente à permeabilidade relativa:
$$B_{2\parallel} = \frac{\mu_{r2}}{\mu_{r1}} B_{1\parallel}.$$

## Refração das linhas de campo magnético através de meios permeáveis

Em uma interface livre de corrente ($\mathbf{K}_f = \mathbf{0}$) entre meios lineares de permeabilidades $\mu_{r1}$ e $\mu_{r2}$, sejam $\theta_1$ e $\theta_2$ os ângulos que $\mathbf{B}_1$ e $\mathbf{B}_2$ formam com a normal à interface $\hat{\mathbf{n}}$. Dividir $B_{2\parallel}/B_{2\perp}$ por $B_{1\parallel}/B_{1\perp}$ fornece a lei de refração magnetostática:
$$\frac{\tan\theta_2}{\tan\theta_1} = \frac{\mu_{r2}}{\mu_{r1}}.$$
Ao entrar em um núcleo de ferro de alta permeabilidade ($\mu_{r2} \gg \mu_{r1}$), as linhas de campo magnético se curvam acentuadamente *para longe* da normal, de modo que correm quase paralelas à superfície do ferro, canalizando o fluxo através da parede metálica.

## Definição

Através de uma interface suave $S$ que separa o meio 1 ($\mu_1 = \mu_0\mu_{r1}$) e o meio 2 ($\mu_2 = \mu_0\mu_{r2}$) com vetor unitário normal $\hat{\mathbf{n}}$ dirigido do meio 1 para o meio 2, as condições de contorno magnetostáticas são $B_{2\perp} - B_{1\perp} = 0$ (unidade SI $\text{T}$) e $\hat{\mathbf{n}}\times(\mathbf{H}_2 - \mathbf{H}_1) = \mathbf{K}_f$ (unidade SI $\text{A/m}$). Aqui $\mathbf{K}_f$ é a densidade de corrente superficial livre (ampères por metro de largura perpendicular) fluindo estritamente ao longo do plano da fronteira.

## Dedução

1. **$\mathbf{B}$ normal:** Envolva uma porção $\Delta A$ de $S$ dentro de uma caixa gaussiana finíssima de altura $h \to 0$. Quando $h \to 0$, o fluxo pelas paredes laterais se anula e $\oint \mathbf{B}\cdot d\mathbf{A} = 0$ se reduz a $(B_{2\perp} - B_{1\perp})\Delta A = 0$, provando $B_{2\perp} = B_{1\perp}$.
2. **$\mathbf{H}$ tangencial:** Coloque um laço amperiano retangular estreito de largura $L$ paralelo a $S$ e altura $h \to 0$ atravessando $S$, com vetor unitário normal ao laço $\hat{\mathbf{t}}\times\hat{\mathbf{n}}$, onde $\hat{\mathbf{t}}$ é a direção tangencial ao longo do trecho superior no meio 2. Quando $h \to 0$, os trechos verticais não contribuem e o laço encerra a corrente livre $I_{f,\text{enc}} = \mathbf{K}_f \cdot (\hat{\mathbf{t}}\times\hat{\mathbf{n}}) L = (\hat{\mathbf{n}}\times\mathbf{K}_f)\cdot\hat{\mathbf{t}}\,L$. A lei de Ampère fornece $(H_{2,t} - H_{1,t})L = (\mathbf{K}_f\times\hat{\mathbf{n}})\cdot\hat{\mathbf{t}}\,L$, que na forma vetorial é $\hat{\mathbf{n}}\times(\mathbf{H}_2 - \mathbf{H}_1) = \mathbf{K}_f$.

## Exemplo resolvido

Um campo magnético no ar ($\mu_{r1} = 1$) aproxima-se de uma interface plana livre de corrente com um bloco de ferrite mole ($\mu_{r2} = 5$) com componentes $B_{1\perp} = 0,30\text{ T}$ e $B_{1\parallel} = 0,080\text{ T}$. Encontre $B_{2\perp}$, $B_{2\parallel}$ e o módulo total $B_2$ dentro do ferrite.

1. Componente normal (sempre contínua): $B_{2\perp} = B_{1\perp} = 0,30\text{ T}$.
2. Componente tangencial ($\mathbf{K}_f = \mathbf{0} \implies H_{2\parallel} = H_{1\parallel}$):
$$B_{2\parallel} = \frac{\mu_{r2}}{\mu_{r1}} B_{1\parallel} = \frac{5}{1}(0,080\text{ T}) = 0,40\text{ T}.$$
3. Módulo resultante dentro do ferrite:
$$B_2 = \sqrt{B_{2\perp}^2 + B_{2\parallel}^2} = \sqrt{0,30^2 + 0,40^2} = \sqrt{0,09 + 0,16} = 0,50\text{ T}.$$
Verificação de unidades: $\mu_{r2}/\mu_{r1}$ é adimensional, então $B_2$ mantém unidades de $\text{T}$. Observe que $\tan\theta_1 = 0,08/0,30 = 4/15$ enquanto $\tan\theta_2 = 0,40/0,30 = 4/3 = 5\tan\theta_1$.

## Casos limites e validade

- **Limite de blindagem de alta permeabilidade ($\mu_{r2}/\mu_{r1} \to \infty$):** Sair do ferro para o ar força $\tan\theta_{\text{ar}} = (\mu_{r1}/\mu_{r2})\tan\theta_{\text{ferro}} \to 0$, então as linhas de campo magnético emergem virtualmente perpendiculares a uma face de ferro de alto $\mu$, enquanto dentro de uma casca oca de metal-mu as linhas de campo permanecem guiadas dentro da parede em vez de entrar na cavidade.
- **Eletrodinâmica completa:** Tanto $B_{2\perp} = B_{1\perp}$ quanto $\hat{\mathbf{n}}\times(\mathbf{H}_2 - \mathbf{H}_1) = \mathbf{K}_f$ permanecem exatos mesmo para ondas variáveis no tempo, porque a área que se anula do laço amperiano encerra fluxo de corrente de deslocamento nulo.

### Erro comum

Trocar os papéis de $\mathbf{B}$ e $\mathbf{H}$ na fronteira — estabelecendo $H_\perp$ contínuo em vez de $B_\perp$, ou estabelecendo $B_\parallel$ contínuo em vez de $H_\parallel$ — e esquecer que uma lâmina de corrente livre $\mathbf{K}_f$ produz um salto perpendicular a $\mathbf{K}_f$ no plano da fronteira, e não paralelo a ela.

## Conceitos relacionados

Esta aula se baseia em Campo magnético auxiliar H e meios lineares. Ela fornece a base para Reflexão, refração e equações de Fresnel.
