# Energia relativística e quadrimomento

Acelere um elétron em um colisor de partículas e, não importa quanta energia você injete nele, sua velocidade nunca poderá ultrapassar $c$: em vez disso, seu momento relativístico e sua energia cinética crescem sem limite à medida que $\gamma \to \infty$. Combinar energia e trimomento em um único quadrivetor $p^\mu = (E/c, \mathbf{p})$ unifica massa e energia por meio de $E = \gamma m c^2$, fornece a relação energia-momento invariante por referencial $E^2 = (pc)^2 + (mc^2)^2$ e governa todo decaimento de alta energia, colisão de fótons e limiar de produção de pares.

## Definição

Para uma partícula de massa de repouso invariante $m \ge 0$ ($\text{kg}$ ou $\text{MeV}/c^2$) movendo-se com velocidade $\mathbf{v}$ ($\|\mathbf{v}\| < c$, $\beta = v/c$, $\gamma = (1 - \beta^2)^{-1/2}$), o trimomento relativístico é $\mathbf{p} = \gamma m\mathbf{v}$ ($\text{kg}\cdot\text{m/s}$), a energia de repouso é $E_0 = mc^2$, a energia relativística total é $E = \gamma mc^2$ e a energia cinética relativística é $K = (\gamma - 1)mc^2$ ($\text{J}$ ou $\text{MeV}$). O quadrivetor energia-momento é $p^\mu = (E/c, p_x, p_y, p_z)$ com norma de Minkowski ao quadrado
$$p_\mu p^\mu = \left(\frac{E}{c}\right)^2 - \|\mathbf{p}\|^2 = (mc)^2 \iff E^2 = (pc)^2 + (mc^2)^2.$$

## Momento relativístico, energia total e energia cinética

Diferentemente da mecânica newtoniana, em que $K = \frac{1}{2}mv^2$, a energia cinética relativística é $K = (\gamma - 1)mc^2 = E - mc^2$. Ligações algébricas úteis que conectam $\beta$, $p$ e $E$ são $pc = \beta E = \gamma\beta mc^2$ e $v = pc^2/E$. Para um fóton sem massa ($m = 0$), $\beta = 1$ e $E = pc$.

## Massa invariante de sistemas de múltiplas partículas

Em qualquer colisão ou decaimento relativístico isolado, o quadrimomento total $P^\mu = \sum_i p_i^\mu = (E_{\text{tot}}/c, \mathbf{P}_{\text{tot}})$ é estritamente conservado. A massa invariante $M_{\text{inv}}$ do sistema é idêntica em todo referencial inercial:
$$(M_{\text{inv}} c^2)^2 = E_{\text{tot}}^2 - (\|\mathbf{P}_{\text{tot}}\|c)^2.$$
Crucialmente, dois fótons sem massa movendo-se em direções opostas com energia $E_\gamma$ cada um carregam momento total nulo ($\mathbf{P}_{\text{tot}} = \mathbf{0}$), mas têm massa invariante não nula $M_{\text{inv}} = 2E_\gamma/c^2$!

## Cinemática de decaimento relativístico e limiares de reação

Quando uma partícula-mãe estacionária de massa $M$ decai em duas partículas-filhas de massas $m_1$ e $m_2$, conservar $P^\mu = p_1^\mu + p_2^\mu$ fixa a energia da filha 1 puramente em termos das massas:
$$E_1 = \frac{M^2 + m_1^2 - m_2^2}{2M}c^2.$$
Em colisões com alvo fixo, igualar $(P_{\text{inicial}})^2$ no referencial do laboratório a $(M_{\text{final}} c^2)^2$ no referencial do centro de massa no limiar fornece a energia mínima exata do feixe no laboratório sem nunca impulsionar partículas individuais!

## Dedução

Comece de $E = \gamma mc^2$ e $pc = \gamma\beta mc^2$, em que $\gamma^2(1 - \beta^2) = 1$. Subtraia $(pc)^2$ de $E^2$:
$$E^2 - (pc)^2 = \gamma^2(mc^2)^2(1 - \beta^2) = (mc^2)^2.$$
Como $p^\mu = m\,dx^\mu/d\tau$ é uma massa de repouso constante $m$ vezes a quadrivelocidade $u^\mu$, $p^\mu$ transforma-se identicamente a $(ct, \mathbf{r})$ sob transformações de Lorentz, provando que $p_\mu p^\mu = (E/c)^2 - p^2 = (mc)^2$ é estritamente invariante por Lorentz. Para o decaimento de dois corpos $P^\mu = p_1^\mu + p_2^\mu$, isole $p_2^\mu = P^\mu - p_1^\mu$ e eleve ambos os lados ao quadrado no referencial de repouso da partícula-mãe ($P^\mu = (Mc, \mathbf{0})$): $m_2^2 c^2 = M^2 c^2 + m_1^2 c^2 - 2 M E_1/c$, obtendo imediatamente $E_1 = (M^2 + m_1^2 - m_2^2)c^2/(2M)$.

## Exemplo resolvido

Uma partícula com energia de repouso $mc^2 = 12\text{ MeV}$ move-se a $\beta = 3/5$ ($v = 0.6c$). Encontre seu fator de Lorentz $\gamma$, energia total $E$, energia cinética $K$ e momento $pc$ (todos em $\text{MeV}$). Em seguida, encontre a massa invariante $M_{\text{inv}} c^2$ de duas partículas idênticas, cada uma com energia de repouso $3\text{ MeV}$, colidindo frontalmente com energia total $E = 5\text{ MeV}$ cada.

Para a partícula única, $\gamma = 1/\sqrt{1 - (3/5)^2} = 5/4 = 1.25$. A energia total é $E = \gamma mc^2 = (5/4)(12) = 15\text{ MeV}$, a energia cinética é $K = E - mc^2 = 15 - 12 = 3\text{ MeV}$ e o momento é $pc = \beta E = (3/5)(15) = 9\text{ MeV}$ (verificação: $\sqrt{12^2 + 9^2} = \sqrt{144 + 81} = 15\text{ MeV}$!). Para o par frontal, o momento total se cancela ($\mathbf{P}_{\text{tot}} = \mathbf{0}$) e a energia total é $E_{\text{tot}} = 5 + 5 = 10\text{ MeV}$, logo $M_{\text{inv}} c^2 = \sqrt{10^2 - 0^2} = 10\text{ MeV}$—estritamente maior que a soma das energias de repouso $3 + 3 = 6\text{ MeV}$!

## Casos limites e validade

Para $\beta \ll 1$, expandir $\gamma = 1 + \frac{1}{2}\beta^2 + \frac{3}{8}\beta^4 + \dots$ fornece $K = (\gamma - 1)mc^2 \approx \frac{1}{2}mv^2$ e $p = \gamma mv \approx mv$, recuperando suavemente a mecânica newtoniana. Para $m = 0$ (fótons), $E = pc$ e não existe referencial de repouso. A conservação do quadrimomento vale exatamente na relatividade restrita para todas as interações entre partículas e falha globalmente apenas no espaço-tempo curvo em expansão, onde não existe simetria global do tipo temporal de Killing.

### Erro comum

Estudantes frequentemente supõem que a massa invariante de um sistema composto é igual à soma das massas de repouso individuais ($M_{\text{inv}} = m_1 + m_2$). A massa NÃO é aditiva na relatividade restrita: a energia cinética interna aumenta a massa invariante (como no par de $10\text{ MeV}$ acima), enquanto a energia de ligação a diminui (defeito de massa nuclear).

## Conceitos relacionados

Esta aula baseia-se em Relatividade restrita e transformações de Lorentz e em Momento linear e impulso. Ela prepara o terreno para o Tensor de campo eletromagnético relativístico e para o Espalhamento Compton e momento do fóton.
