# Análise de colisões no referencial do centro de massa

No referencial do laboratório, uma colisão entre duas partículas em movimento parece assimétrica e algebricamente pesada. Passar para o referencial inercial do centro de massa (CM) — que se move com velocidade constante $\mathbf{V}_{\text{cm}}$ — transforma toda colisão entre dois corpos em um quadro de simetria natural: o momento total é identicamente nulo antes e depois do impacto, de modo que as duas partículas sempre se movem em direções estritamente opostas com módulos de momento iguais. Em 1D, um impacto elástico simplesmente inverte o sinal das duas velocidades no CM, e um impacto com coeficiente de restituição apenas as multiplica por $-e$.

## Definição

Para duas partículas de massas $m_1, m_2 > 0$ ($\text{kg}$) com velocidades no laboratório $\mathbf{v}_1, \mathbf{v}_2$ ($\text{m/s}$), a velocidade do centro de massa é $\mathbf{V}_{\text{cm}} = (m_1\mathbf{v}_1 + m_2\mathbf{v}_2)/(m_1 + m_2)$. Velocidades com linha denotam movimento no referencial do CM:
$$\mathbf{v}_1' = \mathbf{v}_1 - \mathbf{V}_{\text{cm}} = \frac{m_2}{m_1 + m_2}(\mathbf{v}_1 - \mathbf{v}_2), \qquad \mathbf{v}_2' = \mathbf{v}_2 - \mathbf{V}_{\text{cm}} = -\frac{m_1}{m_1 + m_2}(\mathbf{v}_1 - \mathbf{v}_2).$$
Como a colisão é isolada, $\mathbf{V}_{\text{cm}}$ é constante antes e depois do impacto e o momento total no CM se anula identicamente: $m_1\mathbf{v}_1' + m_2\mathbf{v}_2' = \mathbf{0}$.

## Transformação de velocidades entre os referenciais do laboratório e do CM

Dadas as velocidades no laboratório, subtrair $-\mathbf{V}_{\text{cm}}$ coloca as duas partículas no referencial do CM, onde seus módulos de velocidade estão na razão inversa de suas massas: $|v_1'|/|v_2'| = m_2/m_1$. Depois de resolver a colisão no referencial do CM, somar $+\mathbf{V}_{\text{cm}}$ de volta recupera exatamente as velocidades finais no laboratório $\mathbf{v}_{1f} = \mathbf{v}_{1f}' + \mathbf{V}_{\text{cm}}$ e $\mathbf{v}_{2f} = \mathbf{v}_{2f}' + \mathbf{V}_{\text{cm}}$.

## Reflexão e escala de velocidades no referencial do CM

Em uma colisão 1D com coeficiente de restituição $e \in [0, 1]$, toda velocidade no referencial do CM obedece a uma única lei compacta:
$$v_{1f}' = -e v_{1i}', \qquad v_{2f}' = -e v_{2i}'.$$
Para uma colisão elástica ($e = 1$), as duas partículas simplesmente ricocheteiam de volta com exatamente os mesmos módulos de velocidade no CM ($v_{1f}' = -v_{1i}'$, $v_{2f}' = -v_{2i}'$). Para uma colisão perfeitamente inelástica ($e = 0$), as duas partículas param completamente no referencial do CM ($v_{1f}' = v_{2f}' = 0$).

## Energia cinética disponível e ângulos de espalhamento 2D no CM

A energia cinética total no laboratório se separa de forma limpa em energia de translação do CM, bloqueada, e energia interna disponível no CM:
$$K_{\text{lab}} = K_{\text{cm}} + K' = \frac{1}{2}(m_1 + m_2)V_{\text{cm}}^2 + \frac{1}{2}\mu v_{\text{rel}}^2, \qquad \mu = \frac{m_1 m_2}{m_1 + m_2}.$$
Apenas $K'$ pode ser dissipada como calor ou usada para viabilizar reações endotérmicas. Em uma colisão elástica 2D, os vetores velocidade no CM simplesmente giram de forma rígida por um único ângulo de espalhamento no CM $\theta^*$, sem alterar seus módulos ($\|\mathbf{v}_{1f}'\| = \|\mathbf{v}_{1i}'\|$).

## Dedução

No referencial do CM, o momento total nulo exige $\mathbf{p}_2' = -\mathbf{p}_1'$ antes e depois do impacto. Logo $K' = \frac{p_1'^2}{2m_1} + \frac{p_2'^2}{2m_2} = \frac{p_1'^2}{2}\left(\frac{1}{m_1} + \frac{1}{m_2}\right) = \frac{p_1'^2}{2\mu}$. Em um impacto elástico, $K_f' = K_i'$ força $\|\mathbf{p}_{1f}'\| = \|\mathbf{p}_{1i}'\|$, de modo que $\|\mathbf{v}_{1f}'\| = \|\mathbf{v}_{1i}'\|$ e $\|\mathbf{v}_{2f}'\| = \|\mathbf{v}_{2i}'\|$. Em 1D, inverter a direção dá $v_{1f}' = -v_{1i}'$; transformando de volta para o referencial do laboratório, obtém-se $v_{1f} = -v_{1i}' + V_{\text{cm}} = 2V_{\text{cm}} - v_{1i}$, que se expande de forma idêntica à fórmula elástica padrão em 1D.

## Exemplo resolvido

Dois discos de massas $m_1 = 3\text{ kg}$ e $m_2 = 5\text{ kg}$ deslizam ao longo de uma linha 1D lisa com velocidades no laboratório $v_{1i} = +10\text{ m/s}$ e $v_{2i} = +2\text{ m/s}$, e então colidem elasticamente ($e = 1$). Determine $V_{\text{cm}}$, as velocidades iniciais no CM, a energia cinética disponível no CM $K'$ e as velocidades finais no laboratório.

Calcule a velocidade do centro de massa:
$$V_{\text{cm}} = \frac{3(10) + 5(2)}{3 + 5} = \frac{40}{8} = 5\text{ m/s}.$$
Transforme para o referencial do CM: $v_{1i}' = 10 - 5 = +5\text{ m/s}$ e $v_{2i}' = 2 - 5 = -3\text{ m/s}$ (verificação: $3(5) + 5(-3) = 0$). A energia cinética disponível no CM é $K' = \frac{1}{2}(3)(25) + \frac{1}{2}(5)(9) = 37,5 + 22,5 = 60\text{ J}$ (coincidindo com $\frac{1}{2}\mu v_{\text{rel}}^2 = \frac{1}{2}(15/8)(8)^2 = 60\text{ J}$). A reflexão elástica inverte as duas velocidades no CM: $v_{1f}' = -5\text{ m/s}$ e $v_{2f}' = +3\text{ m/s}$. Transforme de volta para o referencial do laboratório:
$$v_{1f} = -5 + 5 = 0\text{ m/s}, \qquad v_{2f} = 3 + 5 = +8\text{ m/s}.$$
Verificação dimensional: todas as velocidades estão em $\text{m/s}$ e $K'$ está em joules.

## Casos limites e validade

Quando $m_2 \gg m_1$ com $v_{2i} = 0$, $V_{\text{cm}} \to 0$, de modo que o referencial do CM coincide com o referencial do laboratório e $K' \to K_{\text{lab}}$. Quando $m_1 = m_2$ com $v_{2i} = 0$, $V_{\text{cm}} = v_{1i}/2$, de modo que exatamente metade da energia cinética do laboratório está em $K_{\text{cm}}$ e não pode ser dissipada em nenhuma colisão isolada. A transformação de Galileu não relativística $\mathbf{v}' = \mathbf{v} - \mathbf{V}_{\text{cm}}$ deixa de valer em velocidades de colisores de alta energia, nas quais são necessários boosts de Lorentz para o referencial do centro de momento.

### Erro comum

Os estudantes frequentemente esquecem de somar $V_{\text{cm}}$ de volta após inverter as velocidades no CM, reportando $v_{1f}'$ como a velocidade final no laboratório. Sempre verifique a conservação do momento no laboratório $m_1 v_{1f} + m_2 v_{2f} = (m_1 + m_2)V_{\text{cm}}$ como conferência final.

## Conceitos relacionados

Esta aula se apoia em Colisões elásticas em uma e duas dimensões e Centro de massa de sistemas de partículas. Ela prepara o terreno para Redução de forças centrais e potencial efetivo e Energia relativística e quadrimomento.
