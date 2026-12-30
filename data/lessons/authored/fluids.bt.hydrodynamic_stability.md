# Estabilidade hidrodinâmica linear: Rayleigh e Orr-Sommerfeld

A estabilidade hidrodinâmica pergunta se um escoamento laminar permanece suave ou cresce até a turbulência quando perturbado. A teoria da estabilidade linear superpõe pequenas perturbações de modo normal a um escoamento base e determina se sua amplitude cresce ou decai. Para escoamentos de cisalhamento paralelos não viscosos, a equação de Rayleigh fornece o critério do ponto de inflexão para a instabilidade, enquanto a equação de Orr-Sommerfeld viscosa inclui a viscosidade e prevê ondas de Tollmien-Schlichting e números de Reynolds críticos. A teoria explica a transição, mas é limitada a perturbações infinitesimais e escoamentos base simplificados.

## Crescimento e decaimento de modo normal

Na estabilidade linear, uma perturbação cresce ou decai exponencialmente no tempo em uma posição espacial fixa: a amplitude evolui como $A(t) = A_0 e^{\sigma t}$, em que $\sigma$ é a taxa de crescimento. Com amplitude inicial $A_0 = 10\,\mu\text{m}$, taxa de crescimento $\sigma = 0,50\text{ s}^{-1}$ e tempo decorrido $t = 2,0\text{ s}$, $A = 10 e^{1,0} = 27,18\,\mu\text{m}$. Um $\sigma$ positivo significa que o modo é instável e cresce, um $\sigma$ negativo significa decaimento e $\sigma$ nulo é neutro. A teoria linear permanece válida apenas enquanto a amplitude da perturbação se mantém pequena em comparação com a escala de comprimento do escoamento base; uma vez que a saturação não linear se estabelece, essa previsão exponencial deixa de descrever o estado de amplitude finita.

## Taxa de crescimento temporal a partir da velocidade de fase complexa

Uma perturbação de modo normal é escrita com velocidade de fase complexa $c = c_r + i c_i$ e número de onda na direção do escoamento $k$. A frequência temporal é $\omega_r = k c_r$ e a taxa de crescimento é $\omega_i = k c_i$, pois o fator $e^{ik(x-ct)} = e^{ik(x-c_r t)}e^{k c_i t}$. Para $k = 100\text{ m}^{-1}$, $c_r = 2,0\text{ m/s}$ e $c_i = 0,05\text{ m/s}$, a velocidade de fase fornece uma frequência de onda $\omega_r = 200\text{ s}^{-1}$ e taxa de crescimento $\omega_i = 100(0,05) = 5,0\text{ s}^{-1}$. Um $c_i$ positivo produz crescimento no tempo em um x fixo; a taxa de crescimento espacial para frequência fixa seria, em vez disso, $-k_i$. A distinção entre estabilidade temporal e espacial depende de qual quantidade é mantida real na relação de dispersão.

## Critério do ponto de inflexão de Rayleigh

Para escoamento de cisalhamento paralelo não viscoso com perfil de velocidade $U(y)$, a equação de Rayleigh é $(U - c)(\phi'' - k^2\phi) - U''\phi = 0$ para a função de corrente da perturbação. Uma condição necessária para a instabilidade é que $U''(y)$ mude de sinal em algum ponto do domínio, isto é, que o perfil tenha um ponto de inflexão. Para $U(y) = ay + by^2 + cy^3$ com $a = 0,2\text{ s}^{-1}$, $b = 0,3\text{ (m s)}^{-1}$ e $c = 0,5\text{ (m}^2\text{s)}^{-1}$, $U''(y) = 2b + 6cy = 0$ fornece $y = -b/(3c) = -0,200\text{ m}$. Se esse ponto estiver dentro da camada de cisalhamento física, o escoamento pode sustentar modos de instabilidade não viscosos; se $b = 0$, a inflexão está em $y = 0$ e o perfil cúbico tem uma inflexão simétrica nesse ponto.

## Definições e equações governantes

Considere um escoamento base paralelo estacionário $\mathbf{U} = (U(y),0,0)$ em duas dimensões e superponha uma pequena função de corrente de perturbação bidimensional $\psi'(x,y,t) = \phi(y)e^{i\alpha(x - ct)}$ com número de onda $\alpha$ e velocidade de fase complexa $c = c_r + i c_i$. Linearizando a equação da vorticidade em torno do escoamento base, obtém-se a equação de Orr-Sommerfeld
$$(U - c)(D^2 - \alpha^2)\phi - U''\phi = \frac{1}{i\alpha Re}(D^2 - \alpha^2)^2\phi,$$
em que $D = d/dy$ e $Re$ é baseado em uma velocidade e um comprimento característicos. Para escoamento não viscoso ($Re \to \infty$), o lado direito se anula e fornece a equação de Rayleigh $(U-c)(\phi'' - \alpha^2\phi) - U''\phi = 0$. Multiplicando pelo conjugado complexo $\phi^*$, integrando ao longo da camada e tomando a parte imaginária, mostra-se que um modo crescente com $c_i \ne 0$ exige que a integral de $U''|\phi|^2/(U-c)$ se anule de uma forma impossível se $U''$ não mudar de sinal, provando a condição necessária do ponto de inflexão. O termo viscoso é de quarta ordem e requer quatro condições de contorno, tipicamente não deslizamento e impermeabilidade em paredes sólidas. A viscosidade é desestabilizadora em alguns escoamentos de cisalhamento por meio da dinâmica de Orr-Sommerfeld, ainda que amorteça ondas curtas; para o escoamento de Poiseuille plano, o número de Reynolds crítico é cerca de 5772 e, para a camada limite de Blasius, cerca de 520, com ondas de Tollmien-Schlichting amplificando-se antes da ruptura não linear. O crescimento de modo normal é $e^{i\alpha(x-ct)} = e^{i\alpha(x-c_r t)}e^{\alpha c_i t}$, de modo que um $\alpha c_i$ positivo produz crescimento temporal.

## Dedução

Linearize a equação da vorticidade bidimensional. A vorticidade base é $-U'(y)$, e a vorticidade da perturbação é $-\nabla^2\psi' = -(D^2-\alpha^2)\phi e^{i\alpha(x-ct)}$. O transporte total de vorticidade inclui a advecção pelo escoamento base $U\partial_x\omega'$ e a advecção da vorticidade base $v'\,d\omega_0/dy = v'(-U'')$; a difusão viscosa acrescenta $\nu\nabla^2\omega'$. Reunindo os termos e cancelando $e^{i\alpha(x-ct)}$, obtém-se a equação de Orr-Sommerfeld após multiplicar por $Re$ e usar $v' = -i\alpha\phi$. Igualando o coeficiente viscoso ao infinito ou a zero, obtém-se a equação não viscosa de Rayleigh. Para o critério de inflexão, multiplique a equação de Rayleigh por $\phi^*$ e integre de parede a parede: $\int[(U-c)(|\phi'|^2+\alpha^2|\phi|^2)+U''|\phi|^2]dy = 0$ após integração por partes, se $\phi$ se anula nas paredes. Tomando a parte imaginária, obtém-se $c_i\int(|\phi'|^2+\alpha^2|\phi|^2)dy = 0$, a menos que a integral divirja em uma camada crítica onde $U = c_r$; um modo instável discreto com $c_i > 0$ exige, portanto, uma camada crítica ou um ponto de inflexão onde $U''$ mude de sinal para satisfazer a parte real. Para um perfil cúbico, derivar duas vezes fornece $U'' = 2b + 6cy$; resolver fornece o ponto de inflexão.

## Exemplo resolvido

Uma perturbação com amplitude inicial $10\,\mu\text{m}$ cresce a $0,50\text{ s}^{-1}$ durante $2,0\text{ s}$. Encontre sua amplitude final. Um modo com $k = 100\text{ m}^{-1}$ e velocidade de fase complexa $c_r = 2,0\text{ m/s}$, $c_i = 0,05\text{ m/s}$ tem qual taxa de crescimento temporal? Localize o ponto de inflexão de $U(y) = 0,2y + 0,3y^2 + 0,5y^3$.
1. Crescimento: $A = 10e^{0,5(2,0)} = 10e^{1,0} = 27,18\,\mu\text{m}$.
2. Taxa de crescimento: $\omega_i = k c_i = 100(0,05) = 5,0\text{ s}^{-1}$, enquanto a frequência é $\omega_r = k c_r = 200\text{ s}^{-1}$.
3. Inflexão: $U'' = 2(0,3) + 6(0,5)y = 0$ fornece $y = -0,3/3,0 = -0,200\text{ m}$.
A segunda derivada muda de sinal em $-0,20\text{ m}$, satisfazendo a condição necessária de Rayleigh se esse ponto estiver na camada de cisalhamento.

## Contraexemplo

Um estudante lê que um ponto de inflexão é necessário para a instabilidade não viscosa e conclui que qualquer perfil de cisalhamento com um ponto de inflexão deve ser instável. O critério é apenas necessário, não suficiente: um perfil com um ponto de inflexão pode ainda ser estável se o problema de autovalores não tiver modos crescentes, por exemplo porque as condições de contorno da perturbação ou a distribuição de vorticidade os suprimem. Outro contraexemplo é supor que a viscosidade sempre estabiliza: o operador de Orr-Sommerfeld não é autoadjunto, e a viscosidade pode desestabilizar certos escoamentos de cisalhamento, ainda que amorteça pequenas perturbações em fluido em repouso. Por fim, aplicar o critério não viscoso de Rayleigh a um escoamento viscoso limitado por paredes, em que camadas críticas e a viscosidade definem o limiar de instabilidade, ignora os modos de Tollmien-Schlichting.

## Erro comum

Omitir o fator do número de onda em $\omega_i = k c_i$ ou confundir $c_i$ com a taxa de crescimento torna as previsões de crescimento dimensionalmente inconsistentes e defasadas por $k$. Tratar o ponto de inflexão como suficiente em vez de necessário superestima a instabilidade. Na equação de Orr-Sommerfeld, usar condições de contorno de escorregamento nas paredes em vez de não deslizamento remove a física da camada limite e altera os números de Reynolds críticos. Por fim, supor que um modo que cresce linearmente permanece exponencial indefinidamente ignora a saturação não linear e a transição; a teoria linear descreve apenas o crescimento inicial a partir de perturbações infinitesimais.

## Conceitos relacionados

Esta aula baseia-se nas equações de Navier-Stokes para fluidos newtonianos e na Estabilidade de equações diferenciais ordinárias. Ela fornece a base para a transição de laminar para turbulento, as ondas de Tollmien-Schlichting e a modelagem da camada limite turbulenta.
